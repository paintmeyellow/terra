// Package repository
package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSystemRepository_CheckDB(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	ctx := context.Background()
	query := "select now()"

	tests := []struct {
		name    string
		mockFn  func(mConn *MockConnection, mRow *MockRow)
		want    time.Time
		wantErr error
	}{
		{
			name: "Success",
			mockFn: func(mConn *MockConnection, mRow *MockRow) {
				mConn.EXPECT().QueryRow(ctx, query).Return(mRow).Once()
				mRow.EXPECT().Scan(mock.Anything).
					Run(func(dest ...any) {
						if dt, ok := dest[0].(*time.Time); ok {
							*dt = now
						}
					}).
					Return(nil).Once()
			},
			want:    now,
			wantErr: nil,
		},
		{
			name: "Scan Error",
			mockFn: func(mConn *MockConnection, mRow *MockRow) {
				mConn.EXPECT().QueryRow(ctx, query).Return(mRow).Once()
				mRow.EXPECT().Scan(mock.Anything).Return(errors.New("scan failed")).Once()
			},
			want:    time.Time{},
			wantErr: errors.New("scan failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mConn := NewMockConnection(t)
			mRow := NewMockRow(t)

			tt.mockFn(mConn, mRow)

			repo := NewHealthRepository(mConn)
			got, err := repo.CheckDB(ctx)

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr.Error())
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
