package errs

import "net/http"

// Error codes related to real estate properties
var (
	ErrPropertyIdInvalid           = NewNormalError(NormalSubcategoryProperty, 0, http.StatusBadRequest, "property id is invalid")
	ErrPropertyNotFound            = NewNormalError(NormalSubcategoryProperty, 1, http.StatusBadRequest, "property not found")
	ErrPropertyRoomTooManyPictures = NewNormalError(NormalSubcategoryProperty, 2, http.StatusBadRequest, "too many pictures in property room")
)
