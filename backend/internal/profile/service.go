package profile

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Data struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	BirthDate      string `json:"birth_date"`
	Citizenship    string `json:"citizenship"`
	Phone          string `json:"phone"`
	Education      string `json:"education"`
	Institution    string `json:"institution"`
	GraduationYear string `json:"graduation_year"`
	Language       string `json:"language"`
	LanguageLevel  string `json:"language_level"`
	Country        string `json:"country"`
	Degree         string `json:"degree"`
	Field          string `json:"field"`
}
type Service struct{ Repo *Repository }

func (d Data) Validate(complete bool) error {
	b, _ := json.Marshal(d)
	if len(b) > 12000 {
		return errors.New("invalid_profile")
	}
	if d.BirthDate != "" {
		t, e := time.Parse("2006-01-02", d.BirthDate)
		if e != nil || t.After(time.Now()) || t.Year() < 1900 {
			return errors.New("invalid_birth_date")
		}
	}
	if complete {
		for _, v := range []string{d.FirstName, d.LastName, d.BirthDate, d.Citizenship, d.Education, d.Institution, d.GraduationYear, d.Language, d.LanguageLevel, d.Country, d.Degree, d.Field} {
			if strings.TrimSpace(v) == "" {
				return errors.New("profile_incomplete")
			}
		}
	}
	return nil
}
func (s *Service) Save(ctx context.Context, id string, d Data, step int32, complete bool) error {
	if step < 1 || step > 5 {
		return errors.New("invalid_step")
	}
	if e := d.Validate(complete); e != nil {
		return e
	}
	b, e := json.Marshal(d)
	if e != nil {
		return e
	}
	return s.Repo.Save(ctx, id, b, step, complete)
}
