package sqldb

import "github.com/gatedock/gatedock/internal/store"

var _ store.Store = (*DB)(nil)
