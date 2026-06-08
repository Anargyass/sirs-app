package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RekamMedis is the MongoDB document schema for the rekam_medis collection.
// _id is a native BSON ObjectID; its hex string is stored in MySQL RESEP.id_rekam_medis.
type RekamMedis struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty"          json:"_id"`
	IDPasien           string             `bson:"id_pasien"              json:"id_pasien"`
	IDDokter           string             `bson:"id_dokter"              json:"id_dokter"`
	Diagnosis          string             `bson:"diagnosis"              json:"diagnosis"`
	Tindakan           string             `bson:"tindakan"               json:"tindakan"`
	HasilPemeriksaan   string             `bson:"hasil_pemeriksaan"      json:"hasil_pemeriksaan"`
	CatatanDokter      string             `bson:"catatan_dokter"         json:"catatan_dokter"`
	TanggalPemeriksaan time.Time          `bson:"tanggal_pemeriksaan"    json:"tanggal_pemeriksaan"`
}
