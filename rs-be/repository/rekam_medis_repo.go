package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/FpSbd/rs-be/models"
)

// RekamMedisRepository defines the contract for rekam_medis MongoDB collection.
type RekamMedisRepository interface {
	Create(rm *models.RekamMedis) (string, error) // returns hex ObjectID
	FindByID(hexID string) (*models.RekamMedis, error)
	FindByPasienID(idPasien string) ([]models.RekamMedis, error)
	FindByDokterID(idDokter string) ([]models.RekamMedis, error)
	Delete(hexID string) error // compensating rollback only
}

type rekamMedisRepository struct {
	col *mongo.Collection
}

// NewRekamMedisRepository constructs a RekamMedisRepository backed by MongoDB.
func NewRekamMedisRepository(col *mongo.Collection) RekamMedisRepository {
	return &rekamMedisRepository{col: col}
}

func ctx10s() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

// Create inserts a RekamMedis document and returns the generated ObjectID as a hex string.
func (r *rekamMedisRepository) Create(rm *models.RekamMedis) (string, error) {
	rm.ID = primitive.NewObjectID()
	rm.TanggalPemeriksaan = time.Now()

	ctx, cancel := ctx10s()
	defer cancel()

	_, err := r.col.InsertOne(ctx, rm)
	if err != nil {
		return "", err
	}
	return rm.ID.Hex(), nil
}

// FindByID fetches a RekamMedis document by its MongoDB ObjectID hex string.
func (r *rekamMedisRepository) FindByID(hexID string) (*models.RekamMedis, error) {
	oid, err := primitive.ObjectIDFromHex(hexID)
	if err != nil {
		return nil, fmt.Errorf("invalid rekam medis id: %s", hexID)
	}

	ctx, cancel := ctx10s()
	defer cancel()

	var rm models.RekamMedis
	err = r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&rm)
	if err == mongo.ErrNoDocuments {
		return nil, fmt.Errorf("rekam medis with id %s not found", hexID)
	}
	return &rm, err
}

// FindByPasienID retrieves all rekam medis documents for a patient.
func (r *rekamMedisRepository) FindByPasienID(idPasien string) ([]models.RekamMedis, error) {
	ctx, cancel := ctx10s()
	defer cancel()

	cursor, err := r.col.Find(ctx, bson.M{"id_pasien": idPasien})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var items []models.RekamMedis
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.RekamMedis{}
	}
	return items, nil
}

// FindByDokterID retrieves all rekam medis documents for a specific doctor.
func (r *rekamMedisRepository) FindByDokterID(idDokter string) ([]models.RekamMedis, error) {
	ctx, cancel := ctx10s()
	defer cancel()

	cursor, err := r.col.Find(ctx, bson.M{"id_dokter": idDokter})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var items []models.RekamMedis
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.RekamMedis{}
	}
	return items, nil
}

// Delete removes a RekamMedis document — used as compensating rollback when MySQL tx fails.
func (r *rekamMedisRepository) Delete(hexID string) error {
	oid, err := primitive.ObjectIDFromHex(hexID)
	if err != nil {
		return err
	}
	ctx, cancel := ctx10s()
	defer cancel()
	_, err = r.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}
