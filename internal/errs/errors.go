package errs

import "errors"

var ErrInternal = errors.New("internal server error")
var ErrForeignKeyViolated = errors.New("violate foreign key")
var ErrProviderConnect = errors.New("error connect to provider")
var ErrProviderVerify = errors.New("forbidden")