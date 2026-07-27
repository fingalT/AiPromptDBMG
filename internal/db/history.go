package db

import (
	"fmt"
	"time"

	"VibeRefine/model"
)

func (d *DB) SaveRecord(r *model.HistoryRecord) error {
	_, err := d.conn.Exec(
		`INSERT INTO history (id, raw_input, refined, model_used, created_at, tags) VALUES (?, ?, ?, ?, ?, ?)`,
		r.ID, r.RawInput, r.Refined, r.ModelUsed, r.CreatedAt.UTC().Format(time.RFC3339), r.Tags,
	)
	return err
}

func (d *DB) ListRecords(limit, offset int) ([]model.HistoryRecord, error) {
	rows, err := d.conn.Query(
		`SELECT id, raw_input, refined, model_used, created_at, tags FROM history ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.HistoryRecord
	for rows.Next() {
		var r model.HistoryRecord
		var timeStr string
		if err := rows.Scan(&r.ID, &r.RawInput, &r.Refined, &r.ModelUsed, &timeStr, &r.Tags); err != nil {
			return nil, err
		}
		r.CreatedAt, _ = time.Parse(time.RFC3339, timeStr)
		records = append(records, r)
	}
	return records, nil
}

func (d *DB) SearchRecords(keyword string, limit, offset int) ([]model.HistoryRecord, error) {
	rows, err := d.conn.Query(
		`SELECT id, raw_input, refined, model_used, created_at, tags FROM history 
		 WHERE raw_input LIKE ? OR refined LIKE ? OR tags LIKE ?
		 ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []model.HistoryRecord
	for rows.Next() {
		var r model.HistoryRecord
		var timeStr string
		if err := rows.Scan(&r.ID, &r.RawInput, &r.Refined, &r.ModelUsed, &timeStr, &r.Tags); err != nil {
			return nil, err
		}
		r.CreatedAt, _ = time.Parse(time.RFC3339, timeStr)
		records = append(records, r)
	}
	return records, nil
}

func (d *DB) GetRecord(id string) (*model.HistoryRecord, error) {
	var r model.HistoryRecord
	var timeStr string
	err := d.conn.QueryRow(
		`SELECT id, raw_input, refined, model_used, created_at, tags FROM history WHERE id = ?`, id,
	).Scan(&r.ID, &r.RawInput, &r.Refined, &r.ModelUsed, &timeStr, &r.Tags)
	if err != nil {
		return nil, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, timeStr)
	return &r, nil
}

func (d *DB) DeleteRecords(ids []string) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`DELETE FROM history WHERE id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, id := range ids {
		if _, err := stmt.Exec(id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) ClearAll() error {
	_, err := d.conn.Exec(`DELETE FROM history`)
	return err
}

func (d *DB) Count() (int, error) {
	var count int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM history`).Scan(&count)
	return count, err
}

func (d *DB) ImportRecords(records []model.HistoryRecord) (int, error) {
	tx, err := d.conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`INSERT OR IGNORE INTO history (id, raw_input, refined, model_used, created_at, tags) VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	imported := 0
	for _, r := range records {
		result, err := stmt.Exec(r.ID, r.RawInput, r.Refined, r.ModelUsed, r.CreatedAt.UTC().Format(time.RFC3339), r.Tags)
		if err != nil {
			return imported, fmt.Errorf("import record %s: %w", r.ID, err)
		}
		n, _ := result.RowsAffected()
		imported += int(n)
	}
	return imported, tx.Commit()
}

func (d *DB) ExportAll() ([]model.HistoryRecord, error) {
	return d.ListRecords(999999, 0)
}

func (d *DB) UpdateTags(id, tags string) error {
	_, err := d.conn.Exec(`UPDATE history SET tags = ? WHERE id = ?`, tags, id)
	return err
}
