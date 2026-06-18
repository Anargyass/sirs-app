package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// HasilLab represents a single lab test result — embedded in RekamMedis as an array item.
// This demonstrates MongoDB's array-of-embedded-documents capability.
type HasilLab struct {
	NamaTes     string `bson:"nama_tes"      json:"nama_tes"`
	Hasil       string `bson:"hasil"         json:"hasil"`
	Satuan      string `bson:"satuan"        json:"satuan"`
	NilaiNormal string `bson:"nilai_normal"  json:"nilai_normal"`
	Keterangan  string `bson:"keterangan"    json:"keterangan"`
}

// TandaVital represents patient vital signs — embedded as a nested object in RekamMedis.
// This demonstrates MongoDB's nested-document capability.
type TandaVital struct {
	TekananDarah string  `bson:"tekanan_darah" json:"tekanan_darah"`
	Suhu         float64 `bson:"suhu"          json:"suhu"`
	Nadi         int     `bson:"nadi"          json:"nadi"`
	Pernapasan   int     `bson:"pernapasan"    json:"pernapasan"`
	BeratBadan   float64 `bson:"berat_badan"   json:"berat_badan"`
	TinggiBadan  float64 `bson:"tinggi_badan"  json:"tinggi_badan"`
}

// RekamMedis is the MongoDB document schema for the rekam_medis collection.
// _id is a native BSON ObjectID; its hex string is stored in MySQL RESEP.id_rekam_medis.
//
// HasilLabList and TandaVital use omitempty — they are only present in the document
// when the doctor toggles them on, resulting in different document shapes per visit.
type RekamMedis struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty"          json:"_id"`
	IDPasien           string             `bson:"id_pasien"              json:"id_pasien"`
	IDDokter           string             `bson:"id_dokter"              json:"id_dokter"`
	Diagnosis          string             `bson:"diagnosis,omitempty"              json:"diagnosis,omitempty"`
	Tindakan           string             `bson:"tindakan,omitempty"               json:"tindakan,omitempty"`
	HasilPemeriksaan   string             `bson:"hasil_pemeriksaan,omitempty"      json:"hasil_pemeriksaan,omitempty"`
	CatatanDokter      string             `bson:"catatan_dokter,omitempty"         json:"catatan_dokter,omitempty"`
	BiayaJasaDokter    float64            `bson:"biaya_jasa_dokter"      json:"biaya_jasa_dokter"`
	LamaRawatHari      int                `bson:"lama_rawat_hari"        json:"lama_rawat_hari"`
	HasilLabList       []HasilLab         `bson:"hasil_lab,omitempty"    json:"hasil_lab,omitempty"`
	TandaVital         *TandaVital        `bson:"tanda_vital,omitempty"  json:"tanda_vital,omitempty"`
	TanggalPemeriksaan time.Time          `bson:"tanggal_pemeriksaan"    json:"tanggal_pemeriksaan"`
}
