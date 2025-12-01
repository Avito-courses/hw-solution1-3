package courier

import (
	"fmt"

	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

func (r CreateRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if err := validateStatus(r.Status); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	return nil
}

func (r UpdateRequest) Validate() error {
	if r.ID <= 0 {
		return fmt.Errorf("invalid id")
	}

	if r.Name == "" && r.Phone == "" && r.Status == "" {
		return fmt.Errorf("must provide either Name or Phone, or Status")
	}

	if err := validateName(r.Name); r.Name != "" && err != nil {
		return err
	}
	if err := validateStatus(r.Status); r.Status != "" && err != nil {
		return err
	}
	if err := validatePhone(r.Phone); r.Phone != "" && err != nil {
		return err
	}

	return nil
}

func validateStatus(status string) error {
	switch status {
	case courier.StatusAvailable, courier.StatusBusy, courier.StatusPaused:
		return nil
	default:
		return fmt.Errorf("invalid status")
	}
}

func validateName(name string) error {
	if name == "" || len(name) > 100 {
		return fmt.Errorf("name is too long or empty")
	}
	return nil
}

func validatePhone(phone string) error {
	if len(phone) < 10 {
		return fmt.Errorf("phone is too short")
	}
	return nil
}
