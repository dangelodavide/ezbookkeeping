package models

// PropertyType represents real estate property type
type PropertyType byte

// Real estate property types
const (
	PROPERTY_TYPE_APARTMENT PropertyType = 1
	PROPERTY_TYPE_SHOP      PropertyType = 2
	PROPERTY_TYPE_GARAGE    PropertyType = 3
	PROPERTY_TYPE_OTHER     PropertyType = 4
)

// MaxPicturesPerPropertyRoom is the maximum count of pictures per room
const MaxPicturesPerPropertyRoom = 5

// Property represents real estate property data stored in database
type Property struct {
	PropertyId      int64        `xorm:"PK"`
	Uid             int64        `xorm:"INDEX(IDX_property_uid_deleted) NOT NULL"`
	Deleted         bool         `xorm:"INDEX(IDX_property_uid_deleted) NOT NULL"`
	Type            PropertyType `xorm:"NOT NULL"`
	Name            string       `xorm:"VARCHAR(64) NOT NULL"`
	Address         string       `xorm:"VARCHAR(255)"`
	Currency        string       `xorm:"VARCHAR(3) NOT NULL"`
	Area            int64        `xorm:"NOT NULL"`
	PurchasePrice   int64        `xorm:"NOT NULL"`
	CurrentValue    int64        `xorm:"NOT NULL"`
	MonthlyRent     int64        `xorm:"NOT NULL"`
	PurchaseTime    int64
	Comment         string `xorm:"VARCHAR(255)"`
	Rooms           string `xorm:"TEXT"`
	Furnished       bool
	ExcludeFromGain bool
	Tenants         string `xorm:"TEXT"`
	Payments        string `xorm:"TEXT"`
	CreatedUnixTime int64
	UpdatedUnixTime int64
	DeletedUnixTime int64
}

// PropertyRoom represents a room of a property
type PropertyRoom struct {
	Name       string   `json:"name" binding:"required,notBlank,max=64"`
	Area       int64    `json:"area" binding:"min=0"`
	PictureIds []string `json:"pictureIds"`
}

// PropertyTenant represents a tenant (user) of a property
type PropertyTenant struct {
	Id            string `json:"id" binding:"required,max=32"`
	Name          string `json:"name" binding:"required,notBlank,max=64"`
	Phone         string `json:"phone" binding:"max=32"`
	Email         string `json:"email" binding:"max=128"`
	MonthlyAmount int64  `json:"monthlyAmount" binding:"min=0"`
	PaymentDay    string `json:"paymentDay" binding:"max=64"`
	StartDate     string `json:"startDate" binding:"max=10"`
	EndDate       string `json:"endDate" binding:"max=10"`
	Deposit       int64  `json:"deposit" binding:"min=0"`
	Keys          string `json:"keys" binding:"max=255"`
	DeclaredUse   string `json:"declaredUse" binding:"max=255"`
	Note          string `json:"note" binding:"max=255"`
}

// PropertyPayment represents a rent payment record of a property
type PropertyPayment struct {
	Id            string `json:"id" binding:"required,max=32"`
	Month         string `json:"month" binding:"required,len=7"`
	TenantId      string `json:"tenantId" binding:"max=32"`
	Due           int64  `json:"due" binding:"min=0"`
	Paid          int64  `json:"paid" binding:"min=0"`
	PaymentDate   string `json:"paymentDate" binding:"max=10"`
	Method        string `json:"method" binding:"max=32"`
	Note          string `json:"note" binding:"max=255"`
	TransactionId string `json:"transactionId,omitempty" binding:"max=32"`
}

// PropertySaveRequest represents all parameters of property creation or modification request
type PropertySaveRequest struct {
	Id              int64             `json:"id,string" binding:"min=0"`
	Type            PropertyType      `json:"type" binding:"required,min=1,max=4"`
	Name            string            `json:"name" binding:"required,notBlank,max=64"`
	Address         string            `json:"address" binding:"max=255"`
	Currency        string            `json:"currency" binding:"required,len=3,validCurrency"`
	Area            int64             `json:"area" binding:"min=0"`
	PurchasePrice   int64             `json:"purchasePrice" binding:"min=0"`
	CurrentValue    int64             `json:"currentValue" binding:"min=0"`
	MonthlyRent     int64             `json:"monthlyRent" binding:"min=0"`
	PurchaseTime    int64             `json:"purchaseTime" binding:"min=0"`
	Comment         string            `json:"comment" binding:"max=255"`
	Rooms           []PropertyRoom    `json:"rooms" binding:"omitempty,dive"`
	Furnished       bool              `json:"furnished"`
	ExcludeFromGain bool              `json:"excludeFromGain"`
	Tenants         []PropertyTenant  `json:"tenants" binding:"omitempty,dive"`
	Payments        []PropertyPayment `json:"payments" binding:"omitempty,dive"`
}

// PropertyDeleteRequest represents all parameters of property deleting request
type PropertyDeleteRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// PropertyRoomResponse represents a view-object of property room
type PropertyRoomResponse struct {
	Name     string                                 `json:"name"`
	Area     int64                                  `json:"area"`
	Pictures []*TransactionPictureInfoBasicResponse `json:"pictures"`
}

// PropertyInfoResponse represents a view-object of property
type PropertyInfoResponse struct {
	Id              string                  `json:"id"`
	Type            PropertyType            `json:"type"`
	Name            string                  `json:"name"`
	Address         string                  `json:"address"`
	Currency        string                  `json:"currency"`
	Area            int64                   `json:"area"`
	PurchasePrice   int64                   `json:"purchasePrice"`
	CurrentValue    int64                   `json:"currentValue"`
	MonthlyRent     int64                   `json:"monthlyRent"`
	PurchaseTime    int64                   `json:"purchaseTime"`
	Comment         string                  `json:"comment"`
	Rooms           []*PropertyRoomResponse `json:"rooms"`
	Furnished       bool                    `json:"furnished"`
	ExcludeFromGain bool                    `json:"excludeFromGain"`
	Tenants         []PropertyTenant        `json:"tenants"`
	Payments        []PropertyPayment       `json:"payments"`

	LinkedTransactions map[string]*PropertyLinkedTransaction `json:"linkedTransactions"`
}

// PropertyTransactionCandidatesRequest represents all parameters of the request for income transactions that can be linked to rent payments
type PropertyTransactionCandidatesRequest struct {
	PropertyId int64 `form:"property_id,string" binding:"min=0"`
	MinTime    int64 `form:"min_time" binding:"min=0"`
	MaxTime    int64 `form:"max_time" binding:"min=0"`
}

// PropertyLinkedTransaction represents a view-object of an income transaction linked (or linkable) to rent payments
type PropertyLinkedTransaction struct {
	Id           string `json:"id"`
	Time         int64  `json:"time"`
	UtcOffset    int16  `json:"utcOffset"`
	Amount       int64  `json:"amount"`
	AccountId    string `json:"accountId"`
	AccountName  string `json:"accountName"`
	Currency     string `json:"currency"`
	CategoryId   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Comment      string `json:"comment"`
	LinkedPaid   int64  `json:"linkedPaid"`
}
