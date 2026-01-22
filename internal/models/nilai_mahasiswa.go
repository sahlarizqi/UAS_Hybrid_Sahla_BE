package models

import "time"

type NilaiMahasiswa struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	MahasiswaID uint      `gorm:"not null;index" json:"mahasiswa_id"`
	MataKuliah  string    `gorm:"type:varchar(120);not null" json:"mata_kuliah"`
	NilaiAkhir  float64   `gorm:"not null" json:"nilai_akhir"`
	Grade       string    `gorm:"type:varchar(2);not null" json:"grade"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// relation
	Mahasiswa Mahasiswa `gorm:"foreignKey:MahasiswaID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"mahasiswa"`
}
