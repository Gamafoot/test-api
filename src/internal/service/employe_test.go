package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/domain/storage/mocks"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newEmployeServiceTestDeps(t *testing.T) (*employeService, *mocks.StorageMock, *mocks.DepartmentStorageMock, *mocks.EmployeStorageMock, context.Context) {
	t.Helper()

	ctx := context.Background()
	storageMock := mocks.NewStorageMock(t)
	departmentStorageMock := mocks.NewDepartmentStorageMock(t)
	employeStorageMock := mocks.NewEmployeStorageMock(t)
	service := NewEmployeService(storageMock, zap.NewNop().Sugar())

	return service, storageMock, departmentStorageMock, employeStorageMock, ctx
}

func TestEmployeServiceCreateSuccess(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, employeStorageMock, ctx := newEmployeServiceTestDeps(t)
	departmentID := uint(5)
	hiredAt := time.Now().UTC()
	input := entity.CreateEmployeInput{
		FullName: "Максим",
		Position: "Разработчик",
		HiredAt:  &hiredAt,
	}
	employeID := uint(11)
	expected := &entity.Employe{
		ID:            employeID,
		DepartamentID: departmentID,
		FullName:      input.FullName,
		Position:      input.Position,
		HiredAt:       input.HiredAt,
	}

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	storageMock.EXPECT().Employe().Return(employeStorageMock).Times(2)
	employeStorageMock.EXPECT().Create(ctx, departmentID, input).Return(employeID, nil).Once()
	employeStorageMock.EXPECT().GetByID(ctx, employeID).Return(expected, nil).Once()

	result, err := service.Create(ctx, departmentID, input)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestEmployeServiceCreateReturnsDepartmentNotFoundError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, _, ctx := newEmployeServiceTestDeps(t)
	departmentID := uint(5)
	input := entity.CreateEmployeInput{FullName: "Максим", Position: "Разработчик"}
	wantErr := derr.ErrRecordNotFound

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(nil, wantErr).Once()

	result, err := service.Create(ctx, departmentID, input)

	require.ErrorIs(t, err, wantErr)
	require.Nil(t, result)
}

func TestEmployeServiceCreateReturnsCreateError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, employeStorageMock, ctx := newEmployeServiceTestDeps(t)
	departmentID := uint(5)
	input := entity.CreateEmployeInput{FullName: "Максим", Position: "Разработчик"}
	wantErr := errors.New("insert failed")

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	storageMock.EXPECT().Employe().Return(employeStorageMock).Once()
	employeStorageMock.EXPECT().Create(ctx, departmentID, input).Return(uint(0), wantErr).Once()

	result, err := service.Create(ctx, departmentID, input)

	require.ErrorIs(t, err, wantErr)
	require.Nil(t, result)
}

func TestEmployeServiceCreateReturnsGetByIDError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, employeStorageMock, ctx := newEmployeServiceTestDeps(t)
	departmentID := uint(5)
	input := entity.CreateEmployeInput{FullName: "Максим", Position: "Разработчик"}
	employeID := uint(11)
	wantErr := derr.ErrRecordNotFound

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	storageMock.EXPECT().Employe().Return(employeStorageMock).Times(2)
	employeStorageMock.EXPECT().Create(ctx, departmentID, input).Return(employeID, nil).Once()
	employeStorageMock.EXPECT().GetByID(ctx, employeID).Return(nil, wantErr).Once()

	result, err := service.Create(ctx, departmentID, input)

	require.ErrorIs(t, err, wantErr)
	require.Nil(t, result)
}
