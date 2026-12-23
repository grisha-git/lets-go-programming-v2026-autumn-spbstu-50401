package db

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)

	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, database.Close())
	})

	return database, mock
}

func TestNew(t *testing.T) {
	database, _ := newMockDB(t)

	service := New(database)

	require.Same(t, database, service.DB)
}

func TestGetNames(t *testing.T) {
	testNames(
		t,
		"SELECT name FROM users",
		DBService.GetNames,
		[]string{"Bob", "Dan", "Bob"},
	)
}

func TestGetUniqueNames(t *testing.T) {
	testNames(
		t,
		"SELECT DISTINCT name FROM users",
		DBService.GetUniqueNames,
		[]string{"Bob", "Dan"},
	)
}

func testNames(
	t *testing.T,
	query string,
	method func(DBService) ([]string, error),
	expectedNames []string,
) {
	t.Helper()

	queryErr := errors.New("connection failed")
	rowsErr := errors.New("reading failed")

	successRows := sqlmock.NewRows([]string{"name"})

	for _, name := range expectedNames {
		successRows.AddRow(name)
	}

	tests := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		expected    []string
		expectedErr error
		errMessage  string
	}{
		{
			name:     "MultipleRows",
			rows:     successRows,
			expected: expectedNames,
		},
		{
			name: "EmptyRows",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:        "ConnectionError",
			queryErr:    queryErr,
			expectedErr: queryErr,
			errMessage:  "db query: connection failed",
		},
		{
			name: "ScanError",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Bob").
				AddRow(nil),
			errMessage: "rows scanning:",
		},
		{
			name: "RowsError",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Bob").
				AddRow("Dan").
				RowError(1, rowsErr),
			expectedErr: rowsErr,
			errMessage:  "rows error: reading failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			database, mock := newMockDB(t)

			expectation := mock.ExpectQuery(query)

			if tt.queryErr != nil {
				expectation.WillReturnError(tt.queryErr)
			} else {
				expectation.WillReturnRows(tt.rows).
					RowsWillBeClosed()
			}

			service := New(database)

			result, err := method(service)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err, tt.errMessage)
			} else if tt.errMessage != "" {
				require.ErrorContains(t, err, tt.errMessage)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
