package service

import (
	"context"
	"errors"
	"testing"

	"suscord/internal/domain/entity"
	derr "suscord/internal/domain/errors"
	"suscord/internal/domain/storage/mocks"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newDepartmentServiceTestDeps(t *testing.T) (*departmentService, *mocks.StorageMock, *mocks.DepartmentStorageMock, context.Context) {
	t.Helper()

	ctx := context.Background()
	storageMock := mocks.NewStorageMock(t)
	departmentStorageMock := mocks.NewDepartmentStorageMock(t)
	service := NewDepartmentService(storageMock, zap.NewNop().Sugar())

	return service, storageMock, departmentStorageMock, ctx
}

func TestDepartmentServiceGetDetailSuccess(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(10)
	input := entity.GetDetailDepartmentInput{Depth: 2, IncludeEmployees: true}
	expected := &entity.Department{ID: departmentID, Name: "ИТ"}

	storageMock.EXPECT().Department().Return(departmentStorageMock).Twice()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	departmentStorageMock.EXPECT().GetDetailByID(ctx, departmentID, input).Return(expected, nil).Once()

	result, err := service.GetDetail(ctx, departmentID, input)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestDepartmentServiceGetDetailReturnsGetByIDError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(10)
	wantErr := derr.ErrRecordNotFound

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(nil, wantErr).Once()

	result, err := service.GetDetail(ctx, departmentID, entity.GetDetailDepartmentInput{})

	require.ErrorIs(t, err, wantErr)
	require.Nil(t, result)
}

func TestDepartmentServiceCreateSuccessWithRootDepartment(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	input := entity.CreateDepartmentInput{Name: "Маркетинг"}
	newDepartmentID := uint(21)
	expected := &entity.Department{ID: newDepartmentID, Name: input.Name}

	storageMock.EXPECT().Department().Return(departmentStorageMock).Times(3)
	departmentStorageMock.EXPECT().GetParentByName(ctx, input.Name).Return(nil, derr.ErrRecordNotFound).Once()
	departmentStorageMock.EXPECT().Create(ctx, input).Return(newDepartmentID, nil).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, newDepartmentID).Return(expected, nil).Once()

	result, err := service.Create(ctx, input)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestDepartmentServiceCreateReturnsUniqCheckError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	input := entity.CreateDepartmentInput{Name: "Маркетинг"}
	wantErr := derr.ErrDuplicatedKey

	storageMock.EXPECT().Department().Return(departmentStorageMock).Once()
	departmentStorageMock.EXPECT().GetParentByName(ctx, input.Name).Return(nil, wantErr).Once()

	result, err := service.Create(ctx, input)

	require.ErrorIs(t, err, wantErr)
	require.Nil(t, result)
}

func TestDepartmentServiceUpdateReturnsCycleTreeError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(15)
	parentID := uint(99)
	input := entity.UpdateDepartmentInput{
		ParentID:    &parentID,
		ParentIDSet: true,
	}

	storageMock.EXPECT().Department().Return(departmentStorageMock).Times(3)
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, parentID).Return(&entity.Department{ID: parentID}, nil).Once()
	departmentStorageMock.EXPECT().IsDescendant(ctx, departmentID, parentID).Return(true, nil).Once()

	result, err := service.Update(ctx, departmentID, input)

	require.ErrorIs(t, err, derr.ErrCycleTree)
	require.Nil(t, result)
}

func TestDepartmentServiceUpdateSuccess(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(10)
	newParentID := uint(2)
	newName := "Platform"
	input := entity.UpdateDepartmentInput{
		Name:        &newName,
		ParentID:    &newParentID,
		ParentIDSet: true,
	}
	expected := &entity.Department{ID: departmentID, Name: newName, ParentID: &newParentID}

	storageMock.EXPECT().Department().Return(departmentStorageMock).Times(5)
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, newParentID).Return(&entity.Department{ID: newParentID}, nil).Once()
	departmentStorageMock.EXPECT().IsDescendant(ctx, departmentID, newParentID).Return(false, nil).Once()
	departmentStorageMock.EXPECT().Update(ctx, departmentID, input).Return(nil).Once()
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(expected, nil).Once()

	result, err := service.Update(ctx, departmentID, input)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestDepartmentServiceDeleteSuccess(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(42)

	storageMock.EXPECT().Department().Return(departmentStorageMock).Times(2)
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	departmentStorageMock.EXPECT().Delete(ctx, departmentID).Return(nil).Once()

	err := service.Delete(ctx, departmentID)

	require.NoError(t, err)
}

func TestDepartmentServiceDeleteReturnsDeleteError(t *testing.T) {
	t.Parallel()

	service, storageMock, departmentStorageMock, ctx := newDepartmentServiceTestDeps(t)
	departmentID := uint(42)
	wantErr := errors.New("delete failed")

	storageMock.EXPECT().Department().Return(departmentStorageMock).Times(2)
	departmentStorageMock.EXPECT().GetByID(ctx, departmentID).Return(&entity.Department{ID: departmentID}, nil).Once()
	departmentStorageMock.EXPECT().Delete(ctx, departmentID).Return(wantErr).Once()

	err := service.Delete(ctx, departmentID)

	require.ErrorIs(t, err, wantErr)
}
