package espay

import (
	"regexp"
	"strings"
	"sync"
	"time"

	"jaxpay-go-backend/libs/providers"
)

var (
	reAlnum = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	reRefID = regexp.MustCompile(`^[A-Za-z0-9\-_]+$`)
)

// validateVAFields checks the mandatory SNAP VA body fields shared by inquiry and payment.
func validateVAFields(partnerServiceID, customerNo, vaNo, idName, id string) error {
	for _, f := range []struct{ name, v string }{
		{"partnerServiceId", partnerServiceID},
		{"customerNo", customerNo},
		{"virtualAccountNo", vaNo},
		{idName, id},
	} {
		if strings.TrimSpace(f.v) == "" {
			return providers.MissingField(f.name)
		}
	}
	switch {
	case !reAlnum.MatchString(strings.TrimSpace(partnerServiceID)):
		return providers.InvalidField("partnerServiceId")
	case !reAlnum.MatchString(customerNo):
		return providers.InvalidField("customerNo")
	case !reAlnum.MatchString(vaNo):
		return providers.InvalidField("virtualAccountNo")
	case !reRefID.MatchString(id):
		return providers.InvalidField(idName)
	}
	return nil
}

func fieldMsg(base string, err error) string {
	if f := providers.FieldName(err); f != "" {
		return base + " {" + f + "}"
	}
	return base
}

const externalIDTTL = 24 * time.Hour

// externalIDs remembers X-PARTNER-ID|X-EXTERNAL-ID pairs for a day so reuse gets 409.
// In-process only: with several instances, a repeat on another instance is not caught.
type externalIDs struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func (s *externalIDs) claim(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.seen == nil {
		s.seen = map[string]time.Time{}
	}
	for k, t := range s.seen {
		if now.Sub(t) > externalIDTTL {
			delete(s.seen, k)
		}
	}
	if t, ok := s.seen[key]; ok && now.Sub(t) <= externalIDTTL {
		return false
	}
	s.seen[key] = now
	return true
}
