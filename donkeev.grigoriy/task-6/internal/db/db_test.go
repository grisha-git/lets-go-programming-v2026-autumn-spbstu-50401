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
	query := "SELECT name FROM users"

	t.Run("Multiply rows with repetitions", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow("Dan").
			AddRow("Bob")

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Bob", "Dan", "Bob"}, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("EmptyRows", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"})

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetNames()

		require.NoError(t, err)
		require.Nil(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("ConnectionError", func(t *testing.T) {
		database, mock := newMockDB(t)

		expectedErr := errors.New("connection failed")

		mock.ExpectQuery(query).
			WillReturnError(expectedErr)

		service := New(database)

		result, err := service.GetNames()

		require.Nil(t, result)
		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "db query: connection failed")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("ScanError", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow(nil)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetNames()

		require.Nil(t, result)
		require.ErrorContains(t, err, "rows scanning:")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("RowsError", func(t *testing.T) {
		database, mock := newMockDB(t)

		expectedErr := errors.New("reading failed")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow("Dan").
			RowError(1, expectedErr)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetNames()

		require.Nil(t, result)
		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "rows error: reading failed")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetUniqueNames(t *testing.T) {
	query := "SELECT DISTINCT name FROM users"

	t.Run("Multiply rows with repetitions", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow("Dan")

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetUniqueNames()

		require.NoError(t, err)
		require.Equal(t, []string{"Bob", "Dan"}, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("EmptyRows", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"})

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetUniqueNames()

		require.NoError(t, err)
		require.Nil(t, result)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("ConnectionError", func(t *testing.T) {
		database, mock := newMockDB(t)

		expectedErr := errors.New("connection failed")

		mock.ExpectQuery(query).
			WillReturnError(expectedErr)

		service := New(database)

		result, err := service.GetUniqueNames()

		require.Nil(t, result)
		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "db query: connection failed")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("ScanError", func(t *testing.T) {
		database, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow(nil)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetUniqueNames()

		require.Nil(t, result)
		require.ErrorContains(t, err, "rows scanning:")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("RowsError", func(t *testing.T) {
		database, mock := newMockDB(t)

		expectedErr := errors.New("reading failed")

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Bob").
			AddRow("Dan").
			RowError(1, expectedErr)

		mock.ExpectQuery(query).
			WillReturnRows(rows).
			RowsWillBeClosed()

		service := New(database)

		result, err := service.GetUniqueNames()

		require.Nil(t, result)
		require.ErrorIs(t, err, expectedErr)
		require.EqualError(t, err, "rows error: reading failed")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
