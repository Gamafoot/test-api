package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	servicemocks "suscord/internal/service/mocks"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestHandler(t *testing.T) (*http.ServeMux, *servicemocks.ServiceMock, *servicemocks.DepartmentServiceMock, *servicemocks.EmployeServiceMock) {
	t.Helper()

	serviceMock := servicemocks.NewServiceMock(t)
	departmentMock := servicemocks.NewDepartmentServiceMock(t)
	employeMock := servicemocks.NewEmployeServiceMock(t)

	h := NewHandler(validator.New(), serviceMock, zap.NewNop().Sugar())
	mux := http.NewServeMux()
	h.InitRoutes(mux)

	return mux, serviceMock, departmentMock, employeMock
}

func TestGetDetailDepartmentSuccess(t *testing.T) {
	t.Parallel()

	mux, serviceMock, departmentMock, _ := newTestHandler(t)
	createdAt := time.Date(2026, 3, 13, 12, 0, 0, 0, time.UTC)

	serviceMock.EXPECT().Department().Return(departmentMock).Once()
	departmentMock.EXPECT().
		GetDetail(mock.Anything, uint(42), entity.GetDetailDepartmentInput{Depth: 1, IncludeEmployees: true}).
		Return(&entity.Department{ID: 42, Name: "Разработка", CreatedAt: createdAt}, nil).
		Once()

	req := httptest.NewRequest(http.MethodGet, "/departments/42", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var payload map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.EqualValues(t, 42, payload["id"])
	require.Equal(t, "Разработка", payload["name"])
}

func TestGetDetailDepartmentBadDepth(t *testing.T) {
	t.Parallel()

	mux, _, _, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/departments/42?depth=bad", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	require.Contains(t, rec.Body.String(), "depth must be digit")
}

func TestCreateDepartmentSuccess(t *testing.T) {
	t.Parallel()

	mux, serviceMock, departmentMock, _ := newTestHandler(t)
	createdAt := time.Date(2026, 3, 13, 12, 0, 0, 0, time.UTC)

	serviceMock.EXPECT().Department().Return(departmentMock).Once()
	departmentMock.EXPECT().
		Create(mock.Anything, entity.CreateDepartmentInput{Name: "Платформа", ParentID: nil}).
		Return(&entity.Department{ID: 7, Name: "Платформа", CreatedAt: createdAt}, nil).
		Once()

	req := httptest.NewRequest(http.MethodPost, "/departments", bytes.NewBufferString(`{"name":"Платформа"}`))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"id":7`)
	require.Contains(t, rec.Body.String(), `"name":"Платформа"`)
}

func TestUpdateDepartmentConflictOnCycleTree(t *testing.T) {
	t.Parallel()

	mux, serviceMock, departmentMock, _ := newTestHandler(t)
	parentID := uint(99)

	serviceMock.EXPECT().Department().Return(departmentMock).Once()
	departmentMock.EXPECT().
		Update(mock.Anything, uint(15), entity.UpdateDepartmentInput{ParentID: &parentID, ParentIDSet: true}).
		Return(nil, derr.ErrCycleTree).
		Once()

	req := httptest.NewRequest(http.MethodPatch, "/departments/15", bytes.NewBufferString(`{"parent_id":99}`))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
	require.Contains(t, rec.Body.String(), "cannot move department into its subtree")
}

func TestDeleteDepartmentSuccess(t *testing.T) {
	t.Parallel()

	mux, serviceMock, departmentMock, _ := newTestHandler(t)

	serviceMock.EXPECT().Department().Return(departmentMock).Once()
	departmentMock.EXPECT().Delete(mock.Anything, uint(12)).Return(nil).Once()

	req := httptest.NewRequest(http.MethodDelete, "/departments/12", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}
