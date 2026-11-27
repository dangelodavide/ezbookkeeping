package api

import (
	"encoding/json"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// PropertiesApi represents real estate property api
type PropertiesApi struct {
	ApiUsingConfig
	properties *services.PropertyService
	pictures   *services.TransactionPictureService
}

// Initialize a property api singleton instance
var (
	Properties = &PropertiesApi{
		ApiUsingConfig: ApiUsingConfig{
			container: settings.Container,
		},
		properties: services.Properties,
		pictures:   services.TransactionPictures,
	}
)

// PropertyListHandler returns property list of current user
func (a *PropertiesApi) PropertyListHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	properties, err := a.properties.GetAllPropertiesByUid(c, uid)

	if err != nil {
		log.Errorf(c, "[properties.PropertyListHandler] failed to get properties for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.ErrOperationFailed
	}

	result := make([]*models.PropertyInfoResponse, len(properties))

	for i := 0; i < len(properties); i++ {
		result[i] = a.toResponse(c, uid, properties[i])
	}

	return result, nil
}

// PropertySaveHandler saves a new or existed property for current user
func (a *PropertiesApi) PropertySaveHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PropertySaveRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		log.Warnf(c, "[properties.PropertySaveHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	for i := 0; i < len(req.Rooms); i++ {
		if len(req.Rooms[i].PictureIds) > models.MaxPicturesPerPropertyRoom {
			return nil, errs.ErrPropertyRoomTooManyPictures
		}

		for j := 0; j < len(req.Rooms[i].PictureIds); j++ {
			pictureId, err := utils.StringToInt64(req.Rooms[i].PictureIds[j])

			if err != nil {
				return nil, errs.ErrTransactionPictureIdInvalid
			}

			if _, err := a.pictures.GetPictureInfoByPictureId(c, uid, pictureId); err != nil {
				return nil, errs.Or(err, errs.ErrTransactionPictureNotFound)
			}
		}
	}

	if req.Rooms == nil {
		req.Rooms = []models.PropertyRoom{}
	}

	if req.Tenants == nil {
		req.Tenants = []models.PropertyTenant{}
	}

	if req.Payments == nil {
		req.Payments = []models.PropertyPayment{}
	}

	roomsJson, _ := json.Marshal(req.Rooms)
	tenantsJson, _ := json.Marshal(req.Tenants)
	paymentsJson, _ := json.Marshal(req.Payments)

	property := &models.Property{
		PropertyId:      req.Id,
		Uid:             uid,
		Type:            req.Type,
		Name:            req.Name,
		Address:         req.Address,
		Currency:        req.Currency,
		Area:            req.Area,
		PurchasePrice:   req.PurchasePrice,
		CurrentValue:    req.CurrentValue,
		MonthlyRent:     req.MonthlyRent,
		PurchaseTime:    req.PurchaseTime,
		Comment:         req.Comment,
		Rooms:           string(roomsJson),
		Furnished:       req.Furnished,
		ExcludeFromGain: req.ExcludeFromGain,
		Tenants:         string(tenantsJson),
		Payments:        string(paymentsJson),
	}

	if req.Id > 0 {
		err = a.properties.ModifyProperty(c, property)
	} else {
		err = a.properties.CreateProperty(c, property)
	}

	if err != nil {
		log.Errorf(c, "[properties.PropertySaveHandler] failed to save property \"id:%d\" for user \"uid:%d\", because %s", property.PropertyId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[properties.PropertySaveHandler] user \"uid:%d\" has saved property \"id:%d\" successfully", uid, property.PropertyId)

	return a.toResponse(c, uid, property), nil
}

// PropertyDeleteHandler deletes an existed property for current user
func (a *PropertiesApi) PropertyDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PropertyDeleteRequest
	err := c.ShouldBindJSON(&req)

	if err != nil {
		log.Warnf(c, "[properties.PropertyDeleteHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.properties.DeleteProperty(c, uid, req.Id)

	if err != nil {
		log.Errorf(c, "[properties.PropertyDeleteHandler] failed to delete property \"id:%d\" for user \"uid:%d\", because %s", req.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return true, nil
}

func (a *PropertiesApi) toResponse(c *core.WebContext, uid int64, property *models.Property) *models.PropertyInfoResponse {
	var rooms []models.PropertyRoom
	_ = json.Unmarshal([]byte(property.Rooms), &rooms)

	tenants := []models.PropertyTenant{}
	payments := []models.PropertyPayment{}
	_ = json.Unmarshal([]byte(property.Tenants), &tenants)
	_ = json.Unmarshal([]byte(property.Payments), &payments)

	roomResponses := make([]*models.PropertyRoomResponse, 0, len(rooms))

	for i := 0; i < len(rooms); i++ {
		pictures := make([]*models.TransactionPictureInfoBasicResponse, 0, len(rooms[i].PictureIds))

		for j := 0; j < len(rooms[i].PictureIds); j++ {
			pictureId, err := utils.StringToInt64(rooms[i].PictureIds[j])

			if err != nil {
				continue
			}

			pictureInfo, err := a.pictures.GetPictureInfoByPictureId(c, uid, pictureId)

			if err != nil {
				continue
			}

			pictures = append(pictures, a.GetTransactionPictureInfoResponse(pictureInfo))
		}

		roomResponses = append(roomResponses, &models.PropertyRoomResponse{
			Name:     rooms[i].Name,
			Area:     rooms[i].Area,
			Pictures: pictures,
		})
	}

	return &models.PropertyInfoResponse{
		Id:              utils.Int64ToString(property.PropertyId),
		Type:            property.Type,
		Name:            property.Name,
		Address:         property.Address,
		Currency:        property.Currency,
		Area:            property.Area,
		PurchasePrice:   property.PurchasePrice,
		CurrentValue:    property.CurrentValue,
		MonthlyRent:     property.MonthlyRent,
		PurchaseTime:    property.PurchaseTime,
		Comment:         property.Comment,
		Rooms:           roomResponses,
		Furnished:       property.Furnished,
		ExcludeFromGain: property.ExcludeFromGain,
		Tenants:         tenants,
		Payments:        payments,
	}
}
