package mongoerr

import "errors"

var ErrAssertionBson = errors.New("failed to assertion interface to bson.ObjectID")
