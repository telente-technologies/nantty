package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"nantty/modules/ads/src/generated/ent"
)

// CreatorStandingSource reads the same authoritative membership used by wallet.
// The projection is advisory and cannot authorize revenue attribution.
type CreatorStandingSource struct {
	Database *sql.DB
	Schema   string
}

func (source CreatorStandingSource) table() (string, error) {
	if source.Database == nil || source.Schema == "" {
		return "", fmt.Errorf("creator standing database and schema are required")
	}
	return pgx.Identifier{source.Schema, "creator_program_members"}.Sanitize(), nil
}

func (source CreatorStandingSource) IsApproved(ctx context.Context, userId string) (bool, error) {
	if userId == "" {
		return false, nil
	}
	table, err := source.table()
	if err != nil {
		return false, err
	}
	var approved bool
	err = source.Database.QueryRowContext(ctx, "SELECT status = 'approved' AND suspended_at IS NULL FROM "+table+" WHERE user_id = $1", userId).Scan(&approved)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return approved, err
}

// Reconcile refreshes the advisory projection without changing balances or
// authoritative membership. Attribution always rechecks the source.
func (source CreatorStandingSource) Reconcile(ctx context.Context, members CreatorProgramMembers, observedAt time.Time) error {
	table, err := source.table()
	if err != nil {
		return err
	}
	rows, err := source.Database.QueryContext(ctx, "SELECT user_id, status = 'approved' AND suspended_at IS NULL FROM "+table)
	if err != nil {
		return err
	}
	type standing struct {
		id       string
		approved bool
	}
	var snapshot []standing
	for rows.Next() {
		var row standing
		if err := rows.Scan(&row.id, &row.approved); err != nil {
			rows.Close()
			return err
		}
		snapshot = append(snapshot, row)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, row := range snapshot {
		current, err := members.Client.AdCreatorProgramMember.Get(ctx, row.id)
		if err == nil && current.Approved == row.approved {
			continue
		}
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		if err := members.Apply(ctx, row.id, row.approved, observedAt); err != nil {
			return err
		}
	}
	return nil
}
