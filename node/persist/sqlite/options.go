// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package sqlite

import "go.uber.org/zap"

// An Option is a function that configures the Store.
type Option func(*Store)

// WithLog sets the logger for the store.
func WithLog(log *zap.Logger) Option {
	return func(s *Store) {
		s.log = log
	}
}
