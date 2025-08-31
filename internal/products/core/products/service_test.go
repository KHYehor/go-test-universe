package products_test

import (
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
	"universe-test-task/internal/products/core/products"
	"universe-test-task/internal/products/inbound/http/products/dto"
	"universe-test-task/internal/products/outbound/postgres/entities"
)

// Mock repository
type mockRepo struct {
	createFunc func(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error)
	deleteFunc func(ctx context.Context, id int) (int64, error)
	listFunc   func(ctx context.Context, limit, offset int) ([]entities.ProductEntity, int, error)
}

func (m *mockRepo) CreateProduct(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error) {
	return m.createFunc(ctx, body)
}
func (m *mockRepo) DeleteProduct(ctx context.Context, id int) (int64, error) {
	return m.deleteFunc(ctx, id)
}
func (m *mockRepo) ListProductsPaginated(ctx context.Context, limit, offset int) ([]entities.ProductEntity, int, error) {
	return m.listFunc(ctx, limit, offset)
}

type ev struct{ msg, typ string }

// Mock SQS broker
type mockBroker struct {
	Sent []struct {
		msg string
		typ string
	}
	C   chan ev
	err error
}

func (b *mockBroker) Send(m, t string) error {
	b.C <- ev{msg: m, typ: t}
	return b.err
}

func (b *mockBroker) Receive() ([]types.Message, error) {
	return nil, nil
}

func (b *mockBroker) Delete(_ *string) error {
	return nil
}

func TestCreateProduct(t *testing.T) {
	type CreateProductTestCase struct {
		TestName           string
		MockRepo           *mockRepo
		MockBroker         *mockBroker
		ExpectBrokerCalled bool
		Expected           *entities.ProductEntity
		ExpectedErr        error
	}

	tests := []CreateProductTestCase{
		{
			TestName: "Success",
			MockRepo: &mockRepo{
				createFunc: func(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error) {
					return &entities.ProductEntity{Id: 1, Name: body.Name, Price: body.Price}, nil
				},
			},
			MockBroker:         &mockBroker{C: make(chan ev, 5)},
			ExpectBrokerCalled: true,
			Expected:           &entities.ProductEntity{Id: 1, Name: "Tomato", Price: 10.0},
			ExpectedErr:        nil,
		},
		{
			TestName: "Failure",
			MockRepo: &mockRepo{
				createFunc: func(ctx context.Context, body *dto.CreateProductRequest) (*entities.ProductEntity, error) {
					return nil, errors.New("error")
				},
			},
			MockBroker:         &mockBroker{},
			ExpectBrokerCalled: false,
			Expected:           nil,
			ExpectedErr:        errors.New("error"),
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.TestName, func(t *testing.T) {
			svc := products.NewService(testCase.MockRepo, testCase.MockBroker)

			res, err := svc.CreateProduct(context.Background(), &dto.CreateProductRequest{Name: "Tomato", Price: 10.0})

			assert.Equal(t, testCase.Expected, res)
			assert.Equal(t, testCase.ExpectedErr, err)
			if testCase.ExpectBrokerCalled {
				select {
				case e := <-testCase.MockBroker.C:
					assert.Equal(t, "created", e.typ)
				case <-time.After(200 * time.Millisecond):
					t.Fatal("expected broker.Send to be called")
				}
			}
		})
	}

}

func TestDeleteProduct(t *testing.T) {
	type DeleteTestCase struct {
		Name                 string
		MockRepo             *mockRepo
		MockBroker           *mockBroker
		InputID              int
		ExpectedErr          error
		ExpectedBrokerCalled bool
	}

	tests := []DeleteTestCase{
		{
			Name: "Success",
			MockRepo: &mockRepo{
				deleteFunc: func(ctx context.Context, id int) (int64, error) {
					return 1, nil
				},
			},
			MockBroker:           &mockBroker{C: make(chan ev, 5)},
			InputID:              2,
			ExpectedErr:          nil,
			ExpectedBrokerCalled: true,
		},
		{
			Name: "NotFound",
			MockRepo: &mockRepo{
				deleteFunc: func(ctx context.Context, id int) (int64, error) {
					return 0, products.ErrProductNotFound
				},
			},
			MockBroker:           &mockBroker{},
			InputID:              2,
			ExpectedErr:          products.ErrProductNotFound,
			ExpectedBrokerCalled: false,
		},
		{
			Name: "RepoError",
			MockRepo: &mockRepo{
				deleteFunc: func(ctx context.Context, id int) (int64, error) {
					return 0, errors.New("db error")
				},
			},
			MockBroker:           &mockBroker{},
			InputID:              2,
			ExpectedErr:          errors.New("db error"),
			ExpectedBrokerCalled: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			svc := products.NewService(tc.MockRepo, tc.MockBroker)

			err := svc.DeleteProduct(context.Background(), tc.InputID)

			assert.Equal(t, tc.ExpectedErr, err)
			if tc.ExpectedBrokerCalled {
				select {
				case e := <-tc.MockBroker.C:
					assert.Equal(t, "deleted", e.typ)
				case <-time.After(200 * time.Millisecond):
					t.Fatal("expected broker.Send to be called")
				}
			}
		})
	}
}

func TestListProducts(t *testing.T) {
	type ListTestCase struct {
		Name         string
		MockRepo     *mockRepo
		MockBroker   *mockBroker
		Limit        int
		Offset       int
		ExpectedData []entities.ProductEntity
		ExpectedPage *dto.Pagination
		ExpectedErr  error
	}

	tests := []ListTestCase{
		{
			Name: "Success_FirstPage",
			MockRepo: &mockRepo{
				listFunc: func(ctx context.Context, limit, offset int) ([]entities.ProductEntity, int, error) {
					return []entities.ProductEntity{
						{Id: 1, Name: "Milk", Price: 2.5},
						{Id: 2, Name: "Bread", Price: 1.3},
					}, 10, nil
				},
			},
			MockBroker:   &mockBroker{},
			Limit:        5,
			Offset:       0,
			ExpectedData: []entities.ProductEntity{{Id: 1, Name: "Milk", Price: 2.5}, {Id: 2, Name: "Bread", Price: 1.3}},
			ExpectedPage: &dto.Pagination{Page: 1, Total: 10, Size: 5},
			ExpectedErr:  nil,
		},
		{
			Name: "Success_SecondPage",
			MockRepo: &mockRepo{
				listFunc: func(ctx context.Context, limit, offset int) ([]entities.ProductEntity, int, error) {
					return []entities.ProductEntity{
						{Id: 6, Name: "Tomato", Price: 2.1},
						{Id: 7, Name: "Cheese", Price: 3.7},
					}, 12, nil
				},
			},
			MockBroker:   &mockBroker{},
			Limit:        5,
			Offset:       5,
			ExpectedData: []entities.ProductEntity{{Id: 6, Name: "Tomato", Price: 2.1}, {Id: 7, Name: "Cheese", Price: 3.7}},
			ExpectedPage: &dto.Pagination{Page: 2, Total: 12, Size: 5},
			ExpectedErr:  nil,
		},
		{
			Name: "RepoError",
			MockRepo: &mockRepo{
				listFunc: func(ctx context.Context, limit, offset int) ([]entities.ProductEntity, int, error) {
					return nil, 0, errors.New("db error")
				},
			},
			MockBroker:   &mockBroker{},
			Limit:        10,
			Offset:       0,
			ExpectedData: nil,
			ExpectedPage: nil,
			ExpectedErr:  errors.New("db error"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			svc := products.NewService(tc.MockRepo, tc.MockBroker)

			gotData, gotPage, err := svc.ListProducts(context.Background(), tc.Limit, tc.Offset)

			assert.Equal(t, tc.ExpectedErr, err)
			assert.Equal(t, tc.ExpectedData, gotData)
			assert.Equal(t, tc.ExpectedPage, gotPage)
		})
	}
}
