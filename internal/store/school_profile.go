package store

import (
	"context"
	"fmt"
	"strings"
)

// SchoolProfile is the letterhead and signer used by every official document.
// A single row makes the source of truth unambiguous.
type SchoolProfile struct {
	Name           string
	NPSN           string
	LetterCode     string
	Address        string
	City           string
	Phone          string
	Email          string
	Website        string
	HeadmasterName string
	HeadmasterNIP  string
}

// LetterReady reports whether an official letter can be issued honestly.
func (p SchoolProfile) LetterReady() bool {
	return strings.TrimSpace(p.Name) != "" && strings.TrimSpace(p.HeadmasterName) != ""
}

func (p *Postgres) SchoolProfile(ctx context.Context) (SchoolProfile, error) {
	var profile SchoolProfile
	err := p.pool.QueryRow(ctx, `
		SELECT name, npsn, letter_code, address, city, phone, email, website,
		       headmaster_name, headmaster_nip
		FROM school_profiles WHERE id = 1
	`).Scan(&profile.Name, &profile.NPSN, &profile.LetterCode, &profile.Address, &profile.City,
		&profile.Phone, &profile.Email, &profile.Website, &profile.HeadmasterName, &profile.HeadmasterNIP)
	if err != nil {
		return SchoolProfile{}, fmt.Errorf("read school profile: %w", err)
	}
	return profile, nil
}

func (p *Postgres) UpdateSchoolProfile(ctx context.Context, profile SchoolProfile) (SchoolProfile, error) {
	profile.Name = strings.TrimSpace(profile.Name)
	profile.NPSN = strings.TrimSpace(profile.NPSN)
	profile.LetterCode = strings.ToUpper(strings.TrimSpace(profile.LetterCode))
	profile.Address = strings.TrimSpace(profile.Address)
	profile.City = strings.TrimSpace(profile.City)
	profile.Phone = strings.TrimSpace(profile.Phone)
	profile.Email = strings.TrimSpace(profile.Email)
	profile.Website = strings.TrimSpace(profile.Website)
	profile.HeadmasterName = strings.TrimSpace(profile.HeadmasterName)
	profile.HeadmasterNIP = strings.TrimSpace(profile.HeadmasterNIP)
	if profile.Name == "" || profile.HeadmasterName == "" {
		return SchoolProfile{}, fmt.Errorf("%w: nama sekolah dan nama kepala sekolah wajib diisi", ErrInvalidMasterData)
	}
	_, err := p.pool.Exec(ctx, `
		INSERT INTO school_profiles
			(id, name, npsn, letter_code, address, city, phone, email, website, headmaster_name, headmaster_nip)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name, npsn = EXCLUDED.npsn, letter_code = EXCLUDED.letter_code,
			address = EXCLUDED.address, city = EXCLUDED.city, phone = EXCLUDED.phone,
			email = EXCLUDED.email, website = EXCLUDED.website,
			headmaster_name = EXCLUDED.headmaster_name, headmaster_nip = EXCLUDED.headmaster_nip,
			updated_at = now()
	`, profile.Name, profile.NPSN, profile.LetterCode, profile.Address, profile.City,
		profile.Phone, profile.Email, profile.Website, profile.HeadmasterName, profile.HeadmasterNIP)
	if err != nil {
		return SchoolProfile{}, fmt.Errorf("save school profile: %w", err)
	}
	return profile, nil
}
