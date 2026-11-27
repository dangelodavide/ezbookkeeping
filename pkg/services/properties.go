package services

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// PropertyService represents real estate property service
type PropertyService struct {
	ServiceUsingDB
	ServiceUsingUuid
}

// Initialize a property service singleton instance
var (
	Properties = &PropertyService{
		ServiceUsingDB: ServiceUsingDB{
			container: datastore.Container,
		},
		ServiceUsingUuid: ServiceUsingUuid{
			container: uuid.Container,
		},
	}
)

// GetAllPropertiesByUid returns all property models of user
func (s *PropertyService) GetAllPropertiesByUid(c core.Context, uid int64) ([]*models.Property, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	var properties []*models.Property
	err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).OrderBy("purchase_time asc, property_id asc").Find(&properties)

	return properties, err
}

// GetPropertyByPropertyId returns a property model according to property id
func (s *PropertyService) GetPropertyByPropertyId(c core.Context, uid int64, propertyId int64) (*models.Property, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	if propertyId <= 0 {
		return nil, errs.ErrPropertyIdInvalid
	}

	property := &models.Property{}
	has, err := s.UserDataDB(uid).NewSession(c).ID(propertyId).Where("uid=? AND deleted=?", uid, false).Get(property)

	if err != nil {
		return nil, err
	} else if !has {
		return nil, errs.ErrPropertyNotFound
	}

	return property, nil
}

// CreateProperty saves a new property model to database
func (s *PropertyService) CreateProperty(c core.Context, property *models.Property) error {
	if property.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	property.PropertyId = s.GenerateUuid(uuid.UUID_TYPE_PROPERTY)

	if property.PropertyId < 1 {
		return errs.ErrSystemIsBusy
	}

	property.Deleted = false
	property.CreatedUnixTime = time.Now().Unix()
	property.UpdatedUnixTime = time.Now().Unix()

	_, err := s.UserDataDB(property.Uid).NewSession(c).Insert(property)
	return err
}

// ModifyProperty saves an existed property model to database
func (s *PropertyService) ModifyProperty(c core.Context, property *models.Property) error {
	if property.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	property.UpdatedUnixTime = time.Now().Unix()

	updatedRows, err := s.UserDataDB(property.Uid).NewSession(c).ID(property.PropertyId).
		Cols("type", "name", "address", "currency", "area", "purchase_price", "current_value", "monthly_rent", "purchase_time", "comment", "rooms", "furnished", "exclude_from_gain", "tenants", "payments", "updated_unix_time").
		Where("uid=? AND deleted=?", property.Uid, false).Update(property)

	if err != nil {
		return err
	} else if updatedRows < 1 {
		return errs.ErrPropertyNotFound
	}

	return nil
}

// DeleteProperty deletes an existed property from database
func (s *PropertyService) DeleteProperty(c core.Context, uid int64, propertyId int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()
	updateModel := &models.Property{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	deletedRows, err := s.UserDataDB(uid).NewSession(c).ID(propertyId).Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=?", uid, false).Update(updateModel)

	if err != nil {
		return err
	} else if deletedRows < 1 {
		return errs.ErrPropertyNotFound
	}

	return nil
}
