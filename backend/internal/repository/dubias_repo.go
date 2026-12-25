package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type dubiasRepository struct{ db *sql.DB }

func NewDubiasRepository(db *sql.DB) service.DubiasRepository { return &dubiasRepository{db: db} }

const dubiasColumns = `id, target_type, target_id, enabled, interval_seconds, options_json,
 tested_model, top_model, top_display_name, outcome, probability, ranking_score, used_outputs,
 detector_version, tokenizer_verdict, result_json, error_message, alert_active, alert_acknowledged,
 last_checked_at, last_telemetry_at, last_telemetry_key, created_at, updated_at`

func scanDubias(row interface{ Scan(...any) error }) (*service.DubiasFingerprintState, error) {
	var s service.DubiasFingerprintState
	var options, verdict, result []byte
	err := row.Scan(&s.ID, &s.TargetType, &s.TargetID, &s.Enabled, &s.IntervalSeconds, &options,
		&s.TestedModel, &s.TopModel, &s.TopDisplayName, &s.Outcome, &s.Probability, &s.RankingScore, &s.UsedOutputs,
		&s.DetectorVersion, &verdict, &result, &s.ErrorMessage, &s.AlertActive, &s.AlertAcknowledged,
		&s.LastCheckedAt, &s.LastTelemetryAt, &s.LastTelemetryKey, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(options, &s.Options); err != nil {
		return nil, err
	}
	s.TokenizerVerdict, s.ResultJSON = verdict, result
	return &s, nil
}

func (r *dubiasRepository) GetByTarget(ctx context.Context, kind string, id int64) (*service.DubiasFingerprintState, error) {
	s, err := scanDubias(r.db.QueryRowContext(ctx, `SELECT `+dubiasColumns+` FROM dubias_fingerprint_states WHERE target_type=$1 AND target_id=$2`, kind, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return s, err
}

func (r *dubiasRepository) list(ctx context.Context, query string, args ...any) ([]*service.DubiasFingerprintState, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var states []*service.DubiasFingerprintState
	for rows.Next() {
		state, err := scanDubias(rows)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return states, rows.Err()
}

func (r *dubiasRepository) BatchGetByTargets(ctx context.Context, kind string, ids []int64) (map[int64]*service.DubiasFingerprintState, error) {
	out := make(map[int64]*service.DubiasFingerprintState, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	states, err := r.list(ctx, `SELECT `+dubiasColumns+` FROM dubias_fingerprint_states WHERE target_type=$1 AND target_id=ANY($2)`, kind, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	for _, s := range states {
		out[s.TargetID] = s
	}
	return out, nil
}

func (r *dubiasRepository) UpsertConfig(ctx context.Context, kind string, id int64, enabled bool, seconds int, opts service.DubiasOptions) (*service.DubiasFingerprintState, error) {
	data, err := json.Marshal(opts)
	if err != nil {
		return nil, err
	}
	return scanDubias(r.db.QueryRowContext(ctx, `INSERT INTO dubias_fingerprint_states
 (target_type,target_id,enabled,interval_seconds,options_json) VALUES ($1,$2,$3,$4,$5)
 ON CONFLICT (target_type,target_id) DO UPDATE SET enabled=EXCLUDED.enabled,
 interval_seconds=EXCLUDED.interval_seconds,options_json=EXCLUDED.options_json,updated_at=NOW()
 RETURNING `+dubiasColumns, kind, id, enabled, seconds, string(data)))
}

func (r *dubiasRepository) UpsertCheckResult(ctx context.Context, s *service.DubiasFingerprintState) (*service.DubiasFingerprintState, error) {
	options := s.Options
	if options.Format == "" {
		options = service.DefaultDubiasOptions()
	}
	data, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	// 配置、上报与检测独立更新。低置信度及失败不能清掉尚未恢复的告警。
	return scanDubias(r.db.QueryRowContext(ctx, `INSERT INTO dubias_fingerprint_states AS current_state
 (target_type,target_id,tested_model,top_model,top_display_name,outcome,probability,ranking_score,
 used_outputs,detector_version,tokenizer_verdict,result_json,error_message,last_checked_at,alert_active,options_json)
 SELECT $1::varchar,$2::bigint,$3,$4,$5,$6::varchar,$7,$8,$9,$10,$11,$12,$13,COALESCE($14,NOW()),$6 IN ('mismatch','not_model'),$15
 WHERE $1 <> 'account' OR EXISTS (SELECT 1 FROM accounts WHERE id=$2 AND deleted_at IS NULL FOR KEY SHARE)
 ON CONFLICT (target_type,target_id) DO UPDATE SET
 tested_model=EXCLUDED.tested_model,top_model=EXCLUDED.top_model,top_display_name=EXCLUDED.top_display_name,
 outcome=EXCLUDED.outcome,probability=EXCLUDED.probability,ranking_score=EXCLUDED.ranking_score,
 used_outputs=EXCLUDED.used_outputs,detector_version=EXCLUDED.detector_version,tokenizer_verdict=EXCLUDED.tokenizer_verdict,
 result_json=EXCLUDED.result_json,error_message=EXCLUDED.error_message,last_checked_at=EXCLUDED.last_checked_at,
 alert_active=CASE WHEN EXCLUDED.alert_active OR EXCLUDED.outcome IN ('match','unlisted') THEN EXCLUDED.alert_active ELSE current_state.alert_active END,
 alert_acknowledged=CASE WHEN EXCLUDED.alert_active OR EXCLUDED.outcome IN ('match','unlisted') THEN FALSE ELSE current_state.alert_acknowledged END,
 updated_at=NOW() RETURNING `+dubiasColumns, s.TargetType, s.TargetID, s.TestedModel, s.TopModel, s.TopDisplayName, s.Outcome,
		s.Probability, s.RankingScore, s.UsedOutputs, s.DetectorVersion, dubiasNullableJSON(s.TokenizerVerdict), dubiasNullableJSON(s.ResultJSON), s.ErrorMessage, s.LastCheckedAt, string(data)))
}

func dubiasNullableJSON(data json.RawMessage) any {
	if len(data) == 0 {
		return nil
	}
	return string(data)
}

func (r *dubiasRepository) ListDueAccounts(ctx context.Context, now time.Time, limit int) ([]*service.DubiasFingerprintState, error) {
	return r.list(ctx, `SELECT `+dubiasColumns+` FROM dubias_fingerprint_states
 WHERE target_type='account' AND enabled=TRUE
 AND (last_checked_at IS NULL OR last_checked_at + interval_seconds * interval '1 second' <= $1)
 AND EXISTS (SELECT 1 FROM accounts a WHERE a.id=target_id AND a.deleted_at IS NULL AND a.status='active')
 ORDER BY last_checked_at NULLS FIRST, target_id LIMIT $2`, now, limit)
}

func (r *dubiasRepository) ListActiveAlerts(ctx context.Context, kind string) ([]*service.DubiasFingerprintState, error) {
	return r.list(ctx, `SELECT `+dubiasColumns+` FROM dubias_fingerprint_states
 WHERE target_type=$1 AND alert_active=TRUE
 AND ($1 <> 'account' OR EXISTS (SELECT 1 FROM accounts a WHERE a.id=target_id AND a.deleted_at IS NULL))
 ORDER BY last_checked_at DESC`, kind)
}

func (r *dubiasRepository) AcknowledgeAlert(ctx context.Context, kind string, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE dubias_fingerprint_states SET alert_acknowledged=TRUE,updated_at=NOW()
 WHERE target_type=$1 AND target_id=$2 AND alert_active=TRUE`, kind, id)
	return err
}

func (r *dubiasRepository) DeleteByTarget(ctx context.Context, kind string, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM dubias_fingerprint_states WHERE target_type=$1 AND target_id=$2`, kind, id)
	return err
}

func (r *dubiasRepository) MarkTelemetrySent(ctx context.Context, kind string, id int64, key string, sentAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE dubias_fingerprint_states SET last_telemetry_key=$3,last_telemetry_at=$4,updated_at=NOW()
 WHERE target_type=$1 AND target_id=$2`, kind, id, key, sentAt)
	return err
}
