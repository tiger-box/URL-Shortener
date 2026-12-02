package domain

import (
	"errors"
	"time"
)

// URL — запись о короткой ссылке целиком: код, исходный адрес,
// служебные поля хранилища и статистика переходов.
// Поля повторяют таблицу urls; сигнатуры репозиториев от их числа не зависят.
//
// ExpiresAt == nil — у ссылки нет срока жизни (вечная), это нормальное
// состояние, а не ошибка. Перед разыменованием проверяйте на nil.
type URL struct {
	ID          int64
	Code        string
	OriginalURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	ClickCount  int64
}

// IsExpired сообщает, истекла ли ссылка на момент now.
// Ссылка без срока (ExpiresAt == nil) не истекает никогда.
// В момент срока ссылка уже истекла: граница включительно,
// как expires_at <= now() в SQL.
// Время передаётся параметром, чтобы одно now действовало на весь запрос,
// а тесты не зависели от часов.
func (u URL) IsExpired(now time.Time) bool {

	if u.ExpiresAt == nil {
		return false
	}
	return !now.Before(*u.ExpiresAt)
}

var (
	ErrNotFound      = errors.New("url not found")
	ErrAlreadyExists = errors.New("code already exists")
	ErrInvalidURL    = errors.New("invalid url")
	ErrCodeConflict  = errors.New("could not find an available code")
)
