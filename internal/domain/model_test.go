package domain_test

import (
	"testing"
	"time"

	"github.com/tiger-box/URL-Shortener/internal/domain"
)

// Правило срока жизни (шаг 3.4):
//   - ExpiresAt == nil — ссылка вечная, никогда не истекает;
//   - в момент срока ссылка уже истекла (граница включительно),
//     как в SQL: истекла = expires_at <= now().
//
// Время фиксированное, без time.Now(): тест детерминирован
// и не зависит от того, когда и как быстро он запущен.
func TestURL_IsExpired(t *testing.T) {
	deadline := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		expiresAt *time.Time
		now       time.Time
		want      bool
	}{
		{
			// Вечная ссылка: метод не должен паниковать на nil.
			name:      "no expiry",
			expiresAt: nil,
			now:       deadline,
			want:      false,
		},
		{
			name:      "second before deadline",
			expiresAt: &deadline,
			now:       deadline.Add(-time.Second),
			want:      false,
		},
		{
			// Граница: отличает !now.Before(срок) от now.After(срок).
			name:      "exactly at deadline",
			expiresAt: &deadline,
			now:       deadline,
			want:      true,
		},
		{
			name:      "second after deadline",
			expiresAt: &deadline,
			now:       deadline.Add(time.Second),
			want:      true,
		},
		{
			// Тот же момент в другом часовом поясе — тот же срок.
			// Ловит сравнение через == вместо Before/Equal.
			name:      "same instant in other time zone",
			expiresAt: &deadline,
			now:       deadline.In(time.FixedZone("UTC+3", 3*60*60)),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := domain.URL{Code: "AAAAA", ExpiresAt: tt.expiresAt}

			if got := u.IsExpired(tt.now); got != tt.want {
				t.Errorf("IsExpired(%v) with ExpiresAt=%v = %v, want %v",
					tt.now, tt.expiresAt, got, tt.want)
			}
		})
	}
}
