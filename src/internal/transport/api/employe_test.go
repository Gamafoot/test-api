package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"suscord/internal/domain/entity"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateEmployeSuccess(t *testing.T) {
	t.Parallel()

	mux, serviceMock, _, employeMock := newTestHandler(t)
	hiredAt := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, 3, 13, 12, 0, 0, 0, time.UTC)

	serviceMock.EXPECT().Employe().Return(employeMock).Once()
	employeMock.EXPECT().
		Create(mock.Anything, uint(5), entity.CreateEmployeInput{
			FullName: "Иван Петров",
			Position: "Инженер",
			HiredAt:  &hiredAt,
		}).
		Return(&entity.Employe{
			ID:            3,
			DepartamentID: 5,
			FullName:      "Иван Петров",
			Position:      "Инженер",
			HiredAt:       &hiredAt,
			CreatedAt:     createdAt,
		}, nil).
		Once()

	reqBody := `{"full_name":"Иван Петров","position":"Инженер","hired_at":"2026-03-01T10:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/departments/5/employees", bytes.NewBufferString(reqBody))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"id":3`)
	require.Contains(t, rec.Body.String(), `"full_name":"Иван Петров"`)
}

func TestCreateEmployeInvalidJSON(t *testing.T) {
	t.Parallel()

	mux, _, _, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/departments/5/employees", bytes.NewBufferString(`{"full_name":`))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "invalid JSON")
}
