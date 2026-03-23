package main

import (
	"testing"
	"time"
)

// 1. Тест перехода статусов (Пункт 5.2 ТЗ)
func TestValidateStatusTransition(t *testing.T) {
	tests := []struct {
		old    string
		new    string
		shared bool // ожидаемый результат
	}{
		{"todo", "in_progress", true},  // Можно
		{"in_progress", "done", true},  // Можно
		{"todo", "done", false},        // Нельзя перепрыгивать!
		{"done", "todo", false},        // Назад обычно нельзя по логике ТЗ
	}

	for _, tt := range tests {
		err := validateStatusTransition(tt.old, tt.new)
		if (err == nil) != tt.shared {
			t.Errorf("Переход %s -> %s: ожидалось %v, получено %v", tt.old, tt.new, tt.shared, err == nil)
		}
	}
}

// 2. Тест дедлайна (Пункт 5.2 ТЗ)
func TestValidateDueDate(t *testing.T) {
	pastDate := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	futureDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	if err := validateDueDate(pastDate); err == nil {
		t.Error("Ошибка: система пропустила дедлайн в прошлом")
	}

	if err := validateDueDate(futureDate); err != nil {
		t.Errorf("Ошибка: система отклонила корректный дедлайн: %v", err)
	}
}

// 3. Тест прав на удаление комментария (Пункт 5.3 ТЗ)
func TestCanDeleteComment(t *testing.T) {
	adminRole := "admin"
	memberRole := "member"
	
	commentOwnerID := 10
	otherUserID := 20

	// Админ может всё
	if !canDeleteComment(adminRole, otherUserID, commentOwnerID) {
		t.Error("Админ должен иметь право удалять любые комментарии")
	}

	// Автор может удалить свой
	if !canDeleteComment(memberRole, commentOwnerID, commentOwnerID) {
		t.Error("Автор должен иметь право удалить свой комментарий")
	}

	// Обычный юзер не может удалить чужой
	if canDeleteComment(memberRole, otherUserID, commentOwnerID) {
		t.Error("Пользователь не должен иметь право удалять чужой комментарий")
	}
}