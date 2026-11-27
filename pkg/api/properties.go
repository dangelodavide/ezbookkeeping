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
	properties   *services.PropertyService
	pictures     *services.TransactionPictureService
	transactions *services.TransactionService
	accounts     *services.AccountService
	categories   *services.TransactionCategoryService
}

// Initialize a property api singleton instance
var (
	Properties = &PropertiesApi{
		ApiUsingConfig: ApiUsingConfig{
			container: settings.Container,
		},
		properties:   services.Properties,
		pictures:     services.TransactionPictures,
		transactions: services.Transactions,
		accounts:     services.Accounts,
		categories:   services.TransactionCategories,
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

	a.fillLinkedTransactions(c, uid, result)

	return result, nil
}

// PropertyTransactionCandidatesHandler returns income transactions in a time range that can be linked to rent payments
func (a *PropertiesApi) PropertyTransactionCandidatesHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.PropertyTransactionCandidatesRequest
	err := c.ShouldBindQuery(&req)

	if err != nil {
		log.Warnf(c, "[properties.PropertyTransactionCandidatesHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	maxTime := int64(0)
	minTime := int64(0)

	if req.MaxTime > 0 {
		maxTime = utils.GetMaxTransactionTimeFromUnixTime(req.MaxTime)
	}

	if req.MinTime > 0 {
		minTime = utils.GetMinTransactionTimeFromUnixTime(req.MinTime)
	}

	transactions, err := a.transactions.GetAllSpecifiedTransactions(c, uid, maxTime, minTime, models.TRANSACTION_TYPE_INCOME, nil, nil, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, 200, true)

	if err != nil {
		log.Errorf(c, "[properties.PropertyTransactionCandidatesHandler] failed to get income transactions for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.ErrOperationFailed
	}

	linkedPaid, err := a.getLinkedPaidAmounts(c, uid, req.PropertyId)

	if err != nil {
		log.Errorf(c, "[properties.PropertyTransactionCandidatesHandler] failed to get properties for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.ErrOperationFailed
	}

	return a.toLinkedTransactionResponses(c, uid, transactions, linkedPaid), nil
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

	if validateErr := a.validatePaymentTransactions(c, uid, req.Id, req.Payments); validateErr != nil {
		return nil, validateErr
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

	response := a.toResponse(c, uid, property)
	a.fillLinkedTransactions(c, uid, []*models.PropertyInfoResponse{response})

	return response, nil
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
	pictureToken := ""

	if len(rooms) > 0 {
		token, err := TransactionPictures.GetTransactionPictureToken(c, uid)

		if err != nil {
			log.Warnf(c, "[properties.toResponse] failed to get transaction picture token for user \"uid:%d\", because %s", uid, err.Error())
		} else {
			pictureToken = token
		}
	}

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

			pictures = append(pictures, a.GetTransactionPictureInfoResponse(pictureInfo, pictureToken))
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

// getLinkedPaidAmounts returns the paid amount of all saved rent payments per linked transaction id, excluding the specified property
func (a *PropertiesApi) getLinkedPaidAmounts(c *core.WebContext, uid int64, excludePropertyId int64) (map[int64]int64, error) {
	properties, err := a.properties.GetAllPropertiesByUid(c, uid)

	if err != nil {
		return nil, err
	}

	result := make(map[int64]int64)

	for i := 0; i < len(properties); i++ {
		if properties[i].PropertyId == excludePropertyId {
			continue
		}

		payments := []models.PropertyPayment{}
		_ = json.Unmarshal([]byte(properties[i].Payments), &payments)

		for j := 0; j < len(payments); j++ {
			if transactionId, err := utils.StringToInt64(payments[j].TransactionId); err == nil && transactionId > 0 {
				result[transactionId] += payments[j].Paid
			}
		}
	}

	return result, nil
}

// validatePaymentTransactions checks that linked transactions exist, are incomes and cover all rent payments linked to them
func (a *PropertiesApi) validatePaymentTransactions(c *core.WebContext, uid int64, propertyId int64, payments []models.PropertyPayment) *errs.Error {
	paidByTransaction := make(map[int64]int64)

	for i := 0; i < len(payments); i++ {
		if payments[i].TransactionId == "" || payments[i].TransactionId == "0" {
			payments[i].TransactionId = ""
			continue
		}

		transactionId, err := utils.StringToInt64(payments[i].TransactionId)

		if err != nil || transactionId <= 0 {
			return errs.ErrTransactionIdInvalid
		}

		paidByTransaction[transactionId] += payments[i].Paid
	}

	if len(paidByTransaction) < 1 {
		return nil
	}

	linkedElsewhere, err := a.getLinkedPaidAmounts(c, uid, propertyId)

	if err != nil {
		log.Errorf(c, "[properties.validatePaymentTransactions] failed to get properties for user \"uid:%d\", because %s", uid, err.Error())
		return errs.ErrOperationFailed
	}

	for transactionId, paid := range paidByTransaction {
		transaction, err := a.transactions.GetTransactionByTransactionId(c, uid, transactionId)

		if err != nil {
			return errs.Or(err, errs.ErrTransactionNotFound)
		}

		if transaction.Type != models.TRANSACTION_DB_TYPE_INCOME {
			return errs.ErrPropertyPaymentTransactionNotIncome
		}

		if paid+linkedElsewhere[transactionId] > transaction.Amount {
			return errs.ErrPropertyPaymentExceedsTransaction
		}
	}

	return nil
}

// fillLinkedTransactions adds the information of the linked transactions to property responses
func (a *PropertiesApi) fillLinkedTransactions(c *core.WebContext, uid int64, responses []*models.PropertyInfoResponse) {
	transactionIds := make([]int64, 0)
	seen := make(map[int64]bool)

	for i := 0; i < len(responses); i++ {
		responses[i].LinkedTransactions = make(map[string]*models.PropertyLinkedTransaction)

		for j := 0; j < len(responses[i].Payments); j++ {
			if transactionId, err := utils.StringToInt64(responses[i].Payments[j].TransactionId); err == nil && transactionId > 0 && !seen[transactionId] {
				seen[transactionId] = true
				transactionIds = append(transactionIds, transactionId)
			}
		}
	}

	if len(transactionIds) < 1 {
		return
	}

	transactions, err := a.transactions.GetTransactionsByTransactionIds(c, uid, transactionIds)

	if err != nil {
		log.Warnf(c, "[properties.fillLinkedTransactions] failed to get linked transactions for user \"uid:%d\", because %s", uid, err.Error())
		return
	}

	linkedPaid, err := a.getLinkedPaidAmounts(c, uid, 0)

	if err != nil {
		log.Warnf(c, "[properties.fillLinkedTransactions] failed to get properties for user \"uid:%d\", because %s", uid, err.Error())
		return
	}

	items := a.toLinkedTransactionResponses(c, uid, transactions, linkedPaid)

	for i := 0; i < len(responses); i++ {
		for j := 0; j < len(responses[i].Payments); j++ {
			transactionId := responses[i].Payments[j].TransactionId

			for k := 0; k < len(items); k++ {
				if items[k].Id == transactionId {
					responses[i].LinkedTransactions[transactionId] = items[k]
				}
			}
		}
	}
}

func (a *PropertiesApi) toLinkedTransactionResponses(c *core.WebContext, uid int64, transactions []*models.Transaction, linkedPaid map[int64]int64) []*models.PropertyLinkedTransaction {
	result := make([]*models.PropertyLinkedTransaction, 0, len(transactions))

	if len(transactions) < 1 {
		return result
	}

	accountIds := make([]int64, 0, len(transactions))
	categoryIds := make([]int64, 0, len(transactions))

	for i := 0; i < len(transactions); i++ {
		accountIds = append(accountIds, transactions[i].AccountId)
		categoryIds = append(categoryIds, transactions[i].CategoryId)
	}

	accounts, err := a.accounts.GetAccountsByAccountIds(c, uid, utils.ToUniqueInt64Slice(accountIds))

	if err != nil {
		log.Warnf(c, "[properties.toLinkedTransactionResponses] failed to get accounts for user \"uid:%d\", because %s", uid, err.Error())
		accounts = map[int64]*models.Account{}
	}

	categories, err := a.categories.GetCategoriesByCategoryIds(c, uid, utils.ToUniqueInt64Slice(categoryIds))

	if err != nil {
		log.Warnf(c, "[properties.toLinkedTransactionResponses] failed to get categories for user \"uid:%d\", because %s", uid, err.Error())
		categories = map[int64]*models.TransactionCategory{}
	}

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]
		item := &models.PropertyLinkedTransaction{
			Id:         utils.Int64ToString(transaction.TransactionId),
			Time:       utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime),
			UtcOffset:  transaction.TimezoneUtcOffset,
			Amount:     transaction.Amount,
			AccountId:  utils.Int64ToString(transaction.AccountId),
			CategoryId: utils.Int64ToString(transaction.CategoryId),
			Comment:    transaction.Comment,
			LinkedPaid: linkedPaid[transaction.TransactionId],
		}

		if account, exists := accounts[transaction.AccountId]; exists {
			item.AccountName = account.Name
			item.Currency = account.Currency
		}

		if category, exists := categories[transaction.CategoryId]; exists {
			item.CategoryName = category.Name
		}

		result = append(result, item)
	}

	return result
}
