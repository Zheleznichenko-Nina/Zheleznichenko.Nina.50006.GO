package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"zheleznichenko.nina/task-6/internal/db"
)

var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
	errScan  = errors.New("rows scanning")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expected    []string
		errExpected error
	}{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob")
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			expected: []string{"Alice", "Bob"},
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT name FROM users").WillReturnError(errQuery)
			},
			errExpected: errQuery,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			errExpected: errScan,
		},
		{
			name: "rows error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					RowError(0, errRows)
				mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
			},
			errExpected: errRows,
		},
	}

	for i, tc := range tests {
		row := tc

		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer sqlDB.Close()

			row.setupMock(mock)

			service := db.New(sqlDB)
			names, err := service.GetNames()

			if row.errExpected != nil {
				require.Error(t, err)

				if row.name != "scan error" {
					require.ErrorIs(t, err, row.errExpected)
				}

				require.Nil(t, names, "row: %d, names must be nil", i)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.expected, names, "row: %d, expected: %v, actual: %v", i, row.expected, names)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expected    []string
		errExpected error
	}{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob")
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			expected: []string{"Alice", "Bob"},
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(errQuery)
			},
			errExpected: errQuery,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			errExpected: errScan,
		},
		{
			name: "rows error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					RowError(0, errRows)
				mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
			},
			errExpected: errRows,
		},
	}

	for i, tc := range tests {
		row := tc

		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer sqlDB.Close()

			row.setupMock(mock)

			service := db.New(sqlDB)
			values, err := service.GetUniqueNames()

			if row.errExpected != nil {
				require.Error(t, err)

				if row.name != "scan error" {
					require.ErrorIs(t, err, row.errExpected)
				}

				require.Nil(t, values, "row: %d, values must be nil", i)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.expected, values, "row: %d, expected: %v, actual: %v", i, row.expected, values)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
