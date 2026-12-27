package photobooths

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapPGError(t *testing.T) {
	otherErr := errors.New("connection reset")
	unknownConstraintErr := &pgconn.PgError{
		Code:           uniqueViolationCode,
		ConstraintName: "some_other_constraint",
	}
	nonUniquePGErr := &pgconn.PgError{
		Code:           "22P02",
		ConstraintName: emailConstraintName,
	}

	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "duplicate email constraint",
			err:  &pgconn.PgError{Code: uniqueViolationCode, ConstraintName: emailConstraintName},
			want: ErrDuplicateEmail,
		},
		{
			name: "duplicate phone constraint",
			err:  &pgconn.PgError{Code: uniqueViolationCode, ConstraintName: phoneConstraintName},
			want: ErrDuplicatePhone,
		},
		{
			name: "unknown unique constraint returns original error",
			err:  unknownConstraintErr,
			want: unknownConstraintErr,
		},
		{
			name: "non-unique postgres error returns original error",
			err:  nonUniquePGErr,
			want: nonUniquePGErr,
		},
		{
			name: "non-postgres error returns original error",
			err:  otherErr,
			want: otherErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mapPGError(tc.err)
			if !errors.Is(got, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}
