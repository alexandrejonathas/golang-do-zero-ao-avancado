package errs

import "errors"

var ErrInternal error = errors.New("internal server error")
var ErrForeignKeyViolated = errors.New("violate foreign key")