package campaign

import "errors"

var ErrNotFound = errors.New("campaign not found")
var ErrInvalidStatus = errors.New("invalid campaign status")