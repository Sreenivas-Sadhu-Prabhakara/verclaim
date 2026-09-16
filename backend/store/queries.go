package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Sreenivas-Sadhu-Prabhakara/verclaim/backend/domain"
)

// Every statement in this file obeys the four rules stated at the top of
// sqlite.go: values are bound as ? placeholders, every statement filters on
// profile_id, every write to a provenance-bearing table sets source = 'user'
// explicitly in the same statement, and a date crosses this boundary as the
// strict YYYY-MM-DD text the domain already parses and prints.

const siteColumns = `id, code, ecosystem, kind, title, locator_hint, leaves_open,
	                 anchor_rank, active, source, updated_at`

// ListSites returns the catalogue ordered by code.
func (s *SQLite) ListSites(ctx context.Context, profileID int64, includeRetired bool) ([]domain.Site, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+siteColumns+`
		  FROM version_site
		 WHERE profile_id = ?
		   AND (active = 1 OR ? = 1)
		 ORDER BY code`, profileID, includeRetired)
	if err != nil {
		return nil, fmt.Errorf("list catalogue: %w", err)
	}
	defer rows.Close()

	out := []domain.Site{}
	for rows.Next() {
		site, scanErr := scanSite(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("list catalogue: %w", scanErr)
		}
		out = append(out, site)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list catalogue: %w", err)
	}
	return out, nil
}

// GetSite returns one catalogue entry by code, retired or not.
func (s *SQLite) GetSite(ctx context.Context, profileID int64, code string) (domain.Site, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+siteColumns+`
		  FROM version_site
		 WHERE profile_id = ? AND code = ?`, profileID, code)
	site, err := scanSite(row)
	if err != nil {
		return domain.Site{}, wrapNotFound("get catalogue entry", err)
	}
	return site, nil
}

// UpdateSite replaces the editable fields of one catalogue entry. It sets
// source = 'user', which takes the row out of the reference seed's reach for
// good.
func (s *SQLite) UpdateSite(ctx context.Context, profileID int64, code string, in domain.SiteUpdate) (domain.Site, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE version_site
		   SET ecosystem    = ?,
		       kind         = ?,
		       title        = ?,
		       locator_hint = ?,
		       leaves_open  = ?,
		       anchor_rank  = ?,
		       source       = 'user',
		       updated_at   = ?
		 WHERE profile_id = ? AND code = ?
		RETURNING `+siteColumns,
		string(in.Ecosystem), string(in.Kind), in.Title, in.Locator, in.LeavesOpen,
		int64(in.AnchorRank), nowTimestamp(), profileID, code)
	site, err := scanSite(row)
	if err != nil {
		return domain.Site{}, wrapNotFound("update catalogue entry", err)
	}
	return site, nil
}

// SetSiteActive retires or restores one catalogue entry. It also sets
// source = 'user': a retirement is somebody's decision, and the next reference
// seed must not undo it.
func (s *SQLite) SetSiteActive(ctx context.Context, profileID int64, code string, active bool) (domain.Site, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE version_site
		   SET active     = ?,
		       source     = 'user',
		       updated_at = ?
		 WHERE profile_id = ? AND code = ?
		RETURNING `+siteColumns, active, nowTimestamp(), profileID, code)
	site, err := scanSite(row)
	if err != nil {
		return domain.Site{}, wrapNotFound("set catalogue entry active", err)
	}
	return site, nil
}

const settingColumns = `id, setting_key, label, unit, value_int, source, updated_at`

// ListSettings returns the census's settings ordered by key.
func (s *SQLite) ListSettings(ctx context.Context, profileID int64) ([]domain.Setting, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+settingColumns+`
		  FROM census_setting
		 WHERE profile_id = ?
		 ORDER BY setting_key`, profileID)
	if err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	defer rows.Close()

	out := []domain.Setting{}
	for rows.Next() {
		st, scanErr := scanSetting(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("list settings: %w", scanErr)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	return out, nil
}

// UpdateSetting replaces one setting's value and marks it as the user's.
func (s *SQLite) UpdateSetting(ctx context.Context, profileID int64, key string, valueInt int64) (domain.Setting, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE census_setting
		   SET value_int  = ?,
		       source     = 'user',
		       updated_at = ?
		 WHERE profile_id = ? AND setting_key = ?
		RETURNING `+settingColumns, valueInt, nowTimestamp(), profileID, key)
	st, err := scanSetting(row)
	if err != nil {
		return domain.Setting{}, wrapNotFound("update setting", err)
	}
	return st, nil
}

const censusColumns = `id, reference, title, root_label, taken_on, bundle_text,
	                   file_count, row_count, contradiction_count, drift_count,
	                   undecided_count, source`

// ListCensuses returns saved censuses, newest first, without their rows.
func (s *SQLite) ListCensuses(ctx context.Context, profileID int64, limit int) ([]domain.SavedCensus, error) {
	if limit <= 0 || limit > maxListLimit {
		limit = maxListLimit
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+censusColumns+`
		  FROM census_report
		 WHERE profile_id = ?
		 ORDER BY taken_on DESC, id DESC
		 LIMIT ?`, profileID, limit)
	if err != nil {
		return nil, fmt.Errorf("list censuses: %w", err)
	}
	defer rows.Close()

	out := []domain.SavedCensus{}
	for rows.Next() {
		c, scanErr := scanCensus(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("list censuses: %w", scanErr)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list censuses: %w", err)
	}
	return out, nil
}

// GetCensus returns one saved census with its rows and their occurrences.
func (s *SQLite) GetCensus(ctx context.Context, profileID int64, id int64) (domain.SavedCensus, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+censusColumns+`
		  FROM census_report
		 WHERE profile_id = ? AND id = ?`, profileID, id)
	saved, err := scanCensus(row)
	if err != nil {
		return domain.SavedCensus{}, wrapNotFound("get census", err)
	}

	rows, err := s.censusRows(ctx, profileID, id)
	if err != nil {
		return domain.SavedCensus{}, err
	}
	saved.Rows = rows
	return saved, nil
}

func (s *SQLite) censusRows(ctx context.Context, profileID, censusID int64) ([]domain.Row, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, row_no, site_code, ecosystem, kind, tool, comparison_group,
		       raw_value, normalised, severity, relation, undecided_reason,
		       file_count, site_title, leaves_open, note
		  FROM census_row
		 WHERE profile_id = ? AND census_id = ?
		 ORDER BY row_no`, profileID, censusID)
	if err != nil {
		return nil, fmt.Errorf("get census rows: %w", err)
	}
	defer rows.Close()

	out := []domain.Row{}
	ids := []int64{}
	for rows.Next() {
		var (
			r         domain.Row
			rowID     int64
			ecosystem string
			kind      string
			severity  int64
			relation  string
			reason    string
		)
		if err := rows.Scan(&rowID, &r.RowNo, &r.SiteCode, &ecosystem, &kind, &r.Tool,
			&r.Group, &r.RawValue, &r.Normalised, &severity, &relation, &reason,
			&r.FileCount, &r.SiteTitle, &r.LeavesOpen, &r.Note); err != nil {
			return nil, fmt.Errorf("get census rows: %w", err)
		}
		r.Ecosystem = domain.Ecosystem(ecosystem)
		r.Kind = domain.Kind(kind)
		// A severity outside the four-level scale is carried through as it
		// stands rather than clamped. The interface renders it as "outside the
		// four-level scale", which is true; clamping it would present somebody's
		// typo as a level this app assigned.
		r.Severity = domain.Severity(severity)
		r.Relation = domain.Relation(relation)
		r.UndecidedReason = domain.UndecidedReason(reason)
		out = append(out, r)
		ids = append(ids, rowID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get census rows: %w", err)
	}

	for i, rowID := range ids {
		occ, err := s.occurrencesOf(ctx, profileID, rowID)
		if err != nil {
			return nil, err
		}
		out[i].Occurrences = occ
	}
	return out, nil
}

func (s *SQLite) occurrencesOf(ctx context.Context, profileID, rowID int64) ([]domain.Occurrence, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT path, line_no, locator
		  FROM census_occurrence
		 WHERE profile_id = ? AND row_id = ?
		 ORDER BY occurrence_no`, profileID, rowID)
	if err != nil {
		return nil, fmt.Errorf("get occurrences: %w", err)
	}
	defer rows.Close()

	out := []domain.Occurrence{}
	for rows.Next() {
		var o domain.Occurrence
		if err := rows.Scan(&o.Path, &o.Line, &o.Locator); err != nil {
			return nil, fmt.Errorf("get occurrences: %w", err)
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get occurrences: %w", err)
	}
	return out, nil
}

// CreateCensus saves a census, its rows and their occurrences, in one
// transaction.
//
// The rows come from the census the caller produced, not from a second run in
// here: what a census said on the day is a snapshot, and there must be exactly
// one place it is derived.
func (s *SQLite) CreateCensus(ctx context.Context, profileID int64, in domain.CensusInput, census domain.Census) (domain.SavedCensus, error) {
	if census.Truncated {
		return domain.SavedCensus{}, fmt.Errorf(
			"refusing to save a census that stops at %d rows: it is not the whole table", census.TruncatedAt)
	}

	var saved domain.SavedCensus
	err := withTx(ctx, s.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			INSERT INTO census_report (profile_id, reference, title, root_label, taken_on,
			                           bundle_text, file_count, row_count,
			                           contradiction_count, drift_count, undecided_count, source)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'user')
			RETURNING `+censusColumns,
			profileID, in.Reference, in.Title, in.RootLabel, in.TakenOn.String(), in.Bundle,
			census.FilesRead, len(census.Rows),
			census.CountAt(domain.SevContradiction),
			census.CountAt(domain.SevDrift),
			census.CountAt(domain.SevUndecided))
		c, err := scanCensus(row)
		if err != nil {
			return err
		}

		for _, r := range census.Rows {
			idRow := tx.QueryRowContext(ctx, `
				INSERT INTO census_row (profile_id, census_id, row_no, site_code, ecosystem, kind,
				                        tool, comparison_group, raw_value, normalised, severity,
				                        relation, undecided_reason, file_count, site_title,
				                        leaves_open, note)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				RETURNING id`,
				profileID, c.ID, r.RowNo, r.SiteCode, string(r.Ecosystem), string(r.Kind),
				r.Tool, r.Group, r.RawValue, r.Normalised, int64(r.Severity),
				string(r.Relation), string(r.UndecidedReason), r.FileCount, r.SiteTitle,
				r.LeavesOpen, r.Note)
			var rowID int64
			if err := idRow.Scan(&rowID); err != nil {
				return err
			}
			for i, o := range r.Occurrences {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO census_occurrence (profile_id, row_id, occurrence_no, path, line_no, locator)
					VALUES (?, ?, ?, ?, ?, ?)`,
					profileID, rowID, i+1, o.Path, o.Line, o.Locator); err != nil {
					return err
				}
			}
			c.Rows = append(c.Rows, r)
		}

		saved = c
		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return domain.SavedCensus{}, fmt.Errorf("save census %q: %w", in.Reference, domain.ErrDuplicate)
		}
		return domain.SavedCensus{}, fmt.Errorf("save census: %w", err)
	}
	return saved, nil
}

func scanSite(row rowScanner) (domain.Site, error) {
	var (
		site      domain.Site
		ecosystem string
		kind      string
		rank      int64
		source    string
		updatedAt string
	)
	err := row.Scan(&site.ID, &site.Code, &ecosystem, &kind, &site.Title, &site.Locator,
		&site.LeavesOpen, &rank, &site.Active, &source, &updatedAt)
	if err != nil {
		return domain.Site{}, err
	}
	// An ecosystem or a kind this app does not know is carried through as it
	// stands rather than corrected. The interface renders it as unrecognised
	// and the census compares it with nothing, which is true; silently mapping
	// it onto a known value would present somebody's typo as a classification
	// this app made.
	site.Ecosystem = domain.Ecosystem(ecosystem)
	site.Kind = domain.Kind(kind)
	site.AnchorRank = int(rank)
	site.Source = domain.Source(source)
	if site.UpdatedAt, err = parseTimestamp(updatedAt); err != nil {
		return domain.Site{}, err
	}
	return site, nil
}

func scanSetting(row rowScanner) (domain.Setting, error) {
	var (
		st        domain.Setting
		source    string
		updatedAt string
	)
	err := row.Scan(&st.ID, &st.Key, &st.Label, &st.Unit, &st.ValueInt, &source, &updatedAt)
	if err != nil {
		return domain.Setting{}, err
	}
	st.Source = domain.Source(source)
	if st.UpdatedAt, err = parseTimestamp(updatedAt); err != nil {
		return domain.Setting{}, err
	}
	return st, nil
}

func scanCensus(row rowScanner) (domain.SavedCensus, error) {
	var (
		c       domain.SavedCensus
		takenOn string
		source  string
	)
	err := row.Scan(&c.ID, &c.Reference, &c.Title, &c.RootLabel, &takenOn, &c.Bundle,
		&c.FileCount, &c.RowCount, &c.ContradictionCount, &c.DriftCount,
		&c.UndecidedCount, &source)
	if err != nil {
		return domain.SavedCensus{}, err
	}
	c.Provenance = domain.Source(source)
	// The column is TEXT with a GLOB shape check, so a stored date is parsed
	// back through the same strict parser the API boundary uses. A date that
	// does not parse is an error, not a zero date: a census dated 0001-01-01
	// because the text was unreadable is a wrong figure shown as a fact.
	if c.TakenOn, err = domain.ParseDate(takenOn); err != nil {
		return domain.SavedCensus{}, fmt.Errorf("stored taken_on: %w", err)
	}
	return c, nil
}
