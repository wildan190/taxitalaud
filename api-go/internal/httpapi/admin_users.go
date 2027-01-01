package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

type adminCreateUserBody struct {
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	FullName string   `json:"full_name"`
	Password string   `json:"password"`
	Roles    []string `json:"roles"`
	Driver   *struct {
		LicenseNumber string `json:"license_number"`
		VehicleType   string `json:"vehicle_type"`
		VehiclePlate  string `json:"vehicle_plate"`
		VehicleBrand  string `json:"vehicle_brand"`
		VehicleColor  string `json:"vehicle_color"`
	} `json:"driver"`
}

// adminCreateUser membuat akun penumpang atau driver baru.
func (s *server) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var body adminCreateUserBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	roles := make([]domain.Role, 0, len(body.Roles))
	for _, raw := range body.Roles {
		role, err := domain.ParseRole(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		roles = append(roles, role)
	}

	input := admin.CreateUserInput{
		Email:    body.Email,
		Phone:    body.Phone,
		FullName: body.FullName,
		Password: body.Password,
		Roles:    roles,
	}
	if body.Driver != nil {
		vehicle, err := domain.ParseVehicleType(body.Driver.VehicleType)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		input.Driver = &admin.DriverProfileInput{
			LicenseNumber: body.Driver.LicenseNumber,
			VehicleType:   vehicle,
			VehiclePlate:  body.Driver.VehiclePlate,
			VehicleBrand:  body.Driver.VehicleBrand,
			VehicleColor:  body.Driver.VehicleColor,
		}
	}

	user, driver, err := s.deps.Admin.CreateUser(r.Context(), adminActor(r), input)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toAdminUserDTO(user, driver))
}
