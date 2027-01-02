package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// googleEndpoint adalah endpoint Google Geocoding API (forward & reverse).
const googleEndpoint = "https://maps.googleapis.com/maps/api/geocode/json"

// Google adalah klien geocoding Google Maps Platform. Dipakai bila API key
// Google tersedia agar hasil pencarian alamat lebih akurat di Indonesia.
type Google struct {
	apiKey string
	client *http.Client
	log    *slog.Logger
}

// NewGoogle membuat klien geocoding Google. Bila apiKey kosong, hasil pencarian
// tidak akan berisi data (pemanggil sebaiknya memakai cadangan).
func NewGoogle(apiKey string, log *slog.Logger) *Google {
	if log == nil {
		log = slog.Default()
	}
	return &Google{
		apiKey: strings.TrimSpace(apiKey),
		client: &http.Client{Timeout: defaultTimeout},
		log:    log,
	}
}

var _ Geocoder = (*Google)(nil)

// googleResponse adalah bentuk balasan Google Geocoding API.
type googleResponse struct {
	Status  string `json:"status"`
	Results []struct {
		FormattedAddress string `json:"formatted_address"`
		Geometry         struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
}

// Search mencari lokasi berdasarkan kata kunci alamat, dibatasi wilayah
// Indonesia agar hasil relevan untuk Kabupaten Talaud.
func (g *Google) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Place{}, nil
	}
	params := url.Values{}
	params.Set("address", query)
	params.Set("language", "id")
	params.Set("region", "id")
	params.Set("components", "country:ID")

	var raw googleResponse
	if err := g.get(ctx, params, &raw); err != nil {
		return nil, err
	}
	if raw.Status != "OK" && raw.Status != "ZERO_RESULTS" {
		return nil, fmt.Errorf("geocode: status %s", raw.Status)
	}
	limit = clampLimit(limit)
	places := make([]Place, 0, len(raw.Results))
	for _, item := range raw.Results {
		if len(places) >= limit {
			break
		}
		places = append(places, Place{
			DisplayName: item.FormattedAddress,
			Lat:         item.Geometry.Location.Lat,
			Lng:         item.Geometry.Location.Lng,
		})
	}
	return places, nil
}

// Reverse menamai sebuah koordinat menjadi alamat yang dapat dibaca manusia.
func (g *Google) Reverse(ctx context.Context, point domain.GeoPoint) (*Place, error) {
	if !point.Valid() {
		return nil, domain.ErrValidation("koordinat tidak valid")
	}
	params := url.Values{}
	params.Set("latlng", strconv.FormatFloat(point.Lat, 'f', 7, 64)+","+strconv.FormatFloat(point.Lng, 'f', 7, 64))
	params.Set("language", "id")

	var raw googleResponse
	if err := g.get(ctx, params, &raw); err != nil {
		return nil, err
	}
	if raw.Status != "OK" || len(raw.Results) == 0 {
		return nil, fmt.Errorf("geocode: status %s", raw.Status)
	}
	result := raw.Results[0]
	return &Place{
		DisplayName: result.FormattedAddress,
		Lat:         result.Geometry.Location.Lat,
		Lng:         result.Geometry.Location.Lng,
	}, nil
}

// get menjalankan permintaan GET ke Google lalu mem-parse balasan JSON.
func (g *Google) get(ctx context.Context, params url.Values, dst any) error {
	if g.apiKey == "" {
		return fmt.Errorf("geocode: google maps api key belum dikonfigurasi")
	}
	params.Set("key", g.apiKey)
	endpoint := googleEndpoint + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		g.log.Warn("permintaan geocoding Google gagal", "error", err)
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("geocode: status HTTP %d", resp.StatusCode)
		g.log.Warn("permintaan geocoding Google gagal", "error", err)
		return err
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(dst); err != nil {
		wrapped := fmt.Errorf("geocode: respons google tidak valid: %w", err)
		g.log.Warn("permintaan geocoding Google gagal", "error", err)
		return wrapped
	}
	return nil
}

// clampLimit membatasi jumlah hasil pencarian ke rentang yang wajar.
func clampLimit(limit int) int {
	if limit <= 0 || limit > 20 {
		return 8
	}
	return limit
}
