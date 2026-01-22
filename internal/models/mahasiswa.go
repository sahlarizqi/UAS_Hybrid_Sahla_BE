package models

import "time"

// Nama tabel: mahasiswas (plural default GORM)
type Mahasiswa struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	NIM          string    `json:"nim" gorm:"size:20;uniqueIndex;not null"`
	Nama         string    `json:"nama" gorm:"size:150;not null"`
	ProgramStudi string    `json:"program_studi" gorm:"size:100;not null"`
	Angkatan     int       `json:"angkatan" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
