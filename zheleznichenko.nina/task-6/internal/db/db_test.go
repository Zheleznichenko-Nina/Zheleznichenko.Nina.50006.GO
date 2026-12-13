package db

import (
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func buildMockRows(names []string, rowErr error) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	if rowErr != nil {
		rows.RowError(0, rowErr)
	}

	return rows
}

func TestDBService_GetNames(t *testing.T) {
	errQuery := errors.New("query error")
	errRows := errors.New("rows error")

	testTable := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		errExpected error
		expected    []string
	}{
		{
			name:        "success",
			rows:        buildMockRows([]string{"Alice", "Bob"}, nil),
			queryErr:    nil,
			errExpected: nil,
			expected:    []string{"Alice", "Bob"},
		},
		{
			name:        "query error",
			rows:        nil,
			queryErr:    errQuery,
			errExpected: errQuery,
			expected:    nil,
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				r := sqlmock.NewRows([]string{"name"})
				r.AddRow(driver.Value(nil))

				return r
			}(),
			queryErr:    nil,
			errExpected: errors.New("rows scanning"),
			expected:    nil,
		},
		{
			name:        "rows error",
			rows:        buildMockRows([]string{"Alice"}, errRows),
			queryErr:    nil,
			errExpected: errRows,
			expected:    nil,
		},
	}

	for i, row := range testTable {
		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		exp := mock.ExpectQuery("SELECT name FROM users")
		if row.queryErr != nil {
			exp.WillReturnError(row.queryErr)
		} else {
			exp.WillReturnRows(row.rows)
		}

		dbService := New(sqlDB)
		names, err := dbService.GetNames()
		_ = sqlDB.Close()

		if row.errExpected != nil {
			require.Error(t, err, "row: %d, expected error", i)
			if row.name != "scan error" {
				require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %w, actual error: %w", i, row.errExpected, err)
			}
			require.Nil(t, names, "row: %d, names must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, row.expected, names, "row: %d, expected names: %v, actual names: %v", i, row.expected, names)
		require.NoError(t, mock.ExpectationsWereMet(), "row: %d, unfulfilled mock expectations", i)
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	errQuery := errors.New("query error")
	errRows := errors.New("rows error")

	testTable := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		errExpected error
		expected    []string
	}{
		{
			name:        "success",
			rows:        buildMockRows([]string{"Alice", "Charlie"}, nil),
			queryErr:    nil,
			errExpected: nil,
			expected:    []string{"Alice", "Charlie"},
		},
		{
			name:        "query error",
			rows:        nil,
			queryErr:    errQuery,
			errExpected: errQuery,
			expected:    nil,
		},
		{
			name: "scan error",
			rows: func() *sqlmock.Rows {
				r := sqlmock.NewRows([]string{"name"})
				r.AddRow(driver.Value(nil))

				return r
			}(),
			queryErr:    nil,
			errExpected: errors.New("rows scanning"),
			expected:    nil,
		},
		{
			name:        "rows error",
			rows:        buildMockRows([]string{"Alice"}, errRows),
			queryErr:    nil,
			errExpected: errRows,
			expected:    nil,
		},
	}

	for i, row := range testTable {
		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		exp := mock.ExpectQuery("SELECT DISTINCT name FROM users")
		if row.queryErr != nil {
			exp.WillReturnError(row.queryErr)
		} else {
			exp.WillReturnRows(row.rows)
		}

		dbService := New(sqlDB)
		values, err := dbService.GetUniqueNames()
		_ = sqlDB.Close()

		if row.errExpected != nil {
			require.Error(t, err, "row: %d, expected error", i)
			if row.name != "scan error" {
				require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %w, actual error: %w", i, row.errExpected, err)
			}
			require.Nil(t, values, "row: %d, values must be nil", i)

			continue
		}

		require.NoError(t, err, "row: %d, error must be nil", i)
		require.Equal(t, row.expected, values, "row: %d, expected values: %v, actual values: %v", i, row.expected, values)
		require.NoError(t, mock.ExpectationsWereMet(), "row: %d, unfulfilled mock expectations", i)
	}
}
