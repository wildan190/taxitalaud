// Package geocode mencari lokasi berdasarkan alamat (forward) dan sebaliknya
// menamai sebuah koordinat (reverse) memakai OpenStreetMap Nominatim.
// Layanan ini gratis dan tidak memerlukan API key.
//
// Tujuan utamanya: pengguna cukup mengetik/memilih alamat, tidak pernah
// diminta mengisi latitude/longitude.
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
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

const (
	// defaultTimeout membatasi lama menunggu balasan Nominatim agar permintaan
	// pengguna tidak tertahan saat layanan lambat.
	defaultTimeout = 6 * time.Second
	// maxResponseBytes membatasi ukuran balasan yang dibaca.
	maxResponseBytes = 1 << 20
)

// Place adalah satu hasil geocoding: alamat yang dapat dibaca manusia beserta
// koordinatnya. Bentuknya sengaja datar agar mudah dipakai klien.
type Place struct {
	DisplayName string  `json:"display_name"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

// Client adalah klien HTTP untuk Nominatim.
type Client struct {
	baseURL   string
	userAgent string
	client    *http.Client
	log       *slog.Logger
}

// New membuat klien geocoding. baseURL umumnya https://nominatim.openstreetmap.org
// atau instance Nominatim yang dihosting sendiri.
func New(baseURL, userAgent string, log *slog.Logger) *Client {
	if log == nil {
		log = slog.Default()
	}
	if strings.TrimSpace(userAgent) == "" {
		// Kebijakan penggunaan Nominatim mewajibkan User-Agent yang jelas.
		userAgent = "taxi-talaud-api"
	}
	return &Client{
		baseURL:   strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		userAgent: userAgent,
		client:    &http.Client{Timeout: defaultTimeout},
		log:       log,
	}
}

// rawPlace adalah bentuk balasan Nominatim (lat/lon berupa string).
type rawPlace struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
}

// Search mencari lokasi berdasarkan kata kunci alamat. Hasil dibatasi wilayah
// Indonesia (countrycodes=id) agar pencarian relevan untuk Kabupaten Talaud.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Place{}, nil
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "jsonv2")
	params.Set("limit", strconv.Itoa(limit))
	params.Set("countrycodes", "id")

	var raw []rawPlace
	if err := c.get(ctx, "/search", params, &raw); err != nil {
		return nil, err
	}
	return toPlaces(raw), nil
}

// Reverse menamai sebuah koordinat menjadi alamat yang dapat dibaca manusia.
func (c *Client) Reverse(ctx context.Context, point domain.GeoPoint) (*Place, error) {
	if !point.Valid() {
		return nil, domain.ErrValidation("koordinat tidak valid")
	}
	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(point.Lat, 'f', 7, 64))
	params.Set("lon", strconv.FormatFloat(point.Lng, 'f', 7, 64))
	params.Set("format", "jsonv2")

	var raw rawPlace
	if err := c.get(ctx, "/reverse", params, &raw); err != nil {
		return nil, err
	}
	lat, lng, ok := parseCoords(raw)
	if !ok {
		// Koordinat tidak dikembalikan; pakai koordinat masukan apa adanya.
		lat, lng = point.Lat, point.Lng
	}
	return &Place{DisplayName: raw.DisplayName, Lat: lat, Lng: lng}, nil
}

// get menjalankan permintaan GET ke Nominatim lalu mem-parse balasan JSON.
func (c *Client) get(ctx context.Context, path string, params url.Values, dst any) error {
	endpoint := c.baseURL + path + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		c.warn(err)
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("geocode: status %d", resp.StatusCode)
		c.warn(err)
		return err
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(dst); err != nil {
		wrapped := fmt.Errorf("geocode: respons tidak valid: %w", err)
		c.warn(wrapped)
		return wrapped
	}
	return nil
}

func toPlaces(raw []rawPlace) []Place {
	places := make([]Place, 0, len(raw))
	for _, item := range raw {
		lat, lng, ok := parseCoords(item)
		if !ok {
			continue
		}
		places = append(places, Place{DisplayName: item.DisplayName, Lat: lat, Lng: lng})
	}
	return places
}

func parseCoords(raw rawPlace) (float64, float64, bool) {
	lat, err := strconv.ParseFloat(strings.TrimSpace(raw.Lat), 64)
	if err != nil {
		return 0, 0, false
	}
	lng, err := strconv.ParseFloat(strings.TrimSpace(raw.Lon), 64)
	if err != nil {
		return 0, 0, false
	}
	return lat, lng, true
}

func (c *Client) warn(err error) {
	c.log.Warn("permintaan geocoding gagal", "error", err)
}
