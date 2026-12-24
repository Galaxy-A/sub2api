package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/lib/pq"
)

// OpenAIIdentityProfileRepository 定义 OpenAI 身份模板的数据访问接口。
// 模板池是低基数配置表，不生成 Ent schema，走 raw SQL（仿 dubias_repo）。
type OpenAIIdentityProfileRepository interface {
	List(ctx context.Context) ([]*model.OpenAIIdentityProfile, error)
	GetByID(ctx context.Context, id int64) (*model.OpenAIIdentityProfile, error)
	GetByName(ctx context.Context, name string) (*model.OpenAIIdentityProfile, error)
	GetGlobalDefault(ctx context.Context) (*model.OpenAIIdentityProfile, error)
	Create(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error)
	Update(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error)
	Delete(ctx context.Context, id int64) error
	SetDefault(ctx context.Context, id int64) error
	ListByAccountIDs(ctx context.Context, ids []int64) (map[int64]*model.OpenAIIdentityProfile, error)
}

type openAIIdentityProfileRepository struct{ db *sql.DB }

func NewOpenAIIdentityProfileRepository(db *sql.DB) OpenAIIdentityProfileRepository {
	return &openAIIdentityProfileRepository{db: db}
}

const openAIIdentityProfileColumns = `id, name, scope, is_default, is_builtin, identity_mode,
 originator, client_version, ua_suffix, ua_trailer, version_source, device_id,
 fingerprint_mode, identity_namespace, tls_profile_id, description, extra_json, created_at, updated_at`

func scanOpenAIIdentityProfile(row interface{ Scan(...any) error }) (*model.OpenAIIdentityProfile, error) {
	var p model.OpenAIIdentityProfile
	var extra []byte
	err := row.Scan(&p.ID, &p.Name, &p.Scope, &p.IsDefault, &p.IsBuiltin, &p.IdentityMode,
		&p.Originator, &p.ClientVersion, &p.UASuffix, &p.UATrailer, &p.VersionSource, &p.DeviceID,
		&p.FingerprintMode, &p.IdentityNamespace, &p.TLSProfileID, &p.Description, &extra,
		&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(extra) > 0 {
		p.ExtraJSON = json.RawMessage(extra)
	}
	return &p, nil
}

func (r *openAIIdentityProfileRepository) list(ctx context.Context, query string, args ...any) ([]*model.OpenAIIdentityProfile, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var profiles []*model.OpenAIIdentityProfile
	for rows.Next() {
		p, err := scanOpenAIIdentityProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

func (r *openAIIdentityProfileRepository) List(ctx context.Context) ([]*model.OpenAIIdentityProfile, error) {
	return r.list(ctx, `SELECT `+openAIIdentityProfileColumns+` FROM openai_identity_profiles
 ORDER BY scope DESC, is_default DESC, name ASC`)
}

func (r *openAIIdentityProfileRepository) GetByID(ctx context.Context, id int64) (*model.OpenAIIdentityProfile, error) {
	p, err := scanOpenAIIdentityProfile(r.db.QueryRowContext(ctx,
		`SELECT `+openAIIdentityProfileColumns+` FROM openai_identity_profiles WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *openAIIdentityProfileRepository) GetByName(ctx context.Context, name string) (*model.OpenAIIdentityProfile, error) {
	p, err := scanOpenAIIdentityProfile(r.db.QueryRowContext(ctx,
		`SELECT `+openAIIdentityProfileColumns+` FROM openai_identity_profiles WHERE name=$1`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *openAIIdentityProfileRepository) GetGlobalDefault(ctx context.Context) (*model.OpenAIIdentityProfile, error) {
	p, err := scanOpenAIIdentityProfile(r.db.QueryRowContext(ctx,
		`SELECT `+openAIIdentityProfileColumns+` FROM openai_identity_profiles
 WHERE scope='global' AND is_default=TRUE LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func (r *openAIIdentityProfileRepository) Create(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error) {
	created, err := scanOpenAIIdentityProfile(r.db.QueryRowContext(ctx, `INSERT INTO openai_identity_profiles
 (name, scope, is_default, is_builtin, identity_mode, originator, client_version, ua_suffix, ua_trailer,
  version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description, extra_json)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
 RETURNING `+openAIIdentityProfileColumns,
		p.Name, p.Scope, p.IsDefault, p.IsBuiltin, p.IdentityMode, p.Originator, p.ClientVersion,
		p.UASuffix, p.UATrailer, p.VersionSource, p.DeviceID, p.FingerprintMode, p.IdentityNamespace,
		p.TLSProfileID, p.Description, openAIIdentityProfileExtraJSON(p.ExtraJSON)))
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *openAIIdentityProfileRepository) Update(ctx context.Context, p *model.OpenAIIdentityProfile) (*model.OpenAIIdentityProfile, error) {
	updated, err := scanOpenAIIdentityProfile(r.db.QueryRowContext(ctx, `UPDATE openai_identity_profiles SET
 name=$2, scope=$3, is_default=$4, is_builtin=$5, identity_mode=$6, originator=$7, client_version=$8,
 ua_suffix=$9, ua_trailer=$10, version_source=$11, device_id=$12, fingerprint_mode=$13,
 identity_namespace=$14, tls_profile_id=$15, description=$16, extra_json=$17, updated_at=NOW()
 WHERE id=$1
 RETURNING `+openAIIdentityProfileColumns,
		p.ID, p.Name, p.Scope, p.IsDefault, p.IsBuiltin, p.IdentityMode, p.Originator, p.ClientVersion,
		p.UASuffix, p.UATrailer, p.VersionSource, p.DeviceID, p.FingerprintMode, p.IdentityNamespace,
		p.TLSProfileID, p.Description, openAIIdentityProfileExtraJSON(p.ExtraJSON)))
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *openAIIdentityProfileRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM openai_identity_profiles WHERE id=$1`, id)
	return err
}

// SetDefault 把 id 设为全局唯一默认：先在事务内清掉旧默认，再置新默认，
// 避免部分唯一索引 uq_openai_identity_profile_global_default 冲突。
func (r *openAIIdentityProfileRepository) SetDefault(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE openai_identity_profiles SET is_default=FALSE, updated_at=NOW()
 WHERE scope='global' AND is_default=TRUE`); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE openai_identity_profiles SET is_default=TRUE, updated_at=NOW()
 WHERE id=$1 AND scope='global'`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

// ListByAccountIDs 批量返回一批账号绑定的身份模板，键为模板 ID。
// 账号绑定是 extra 单值，这里一次查回，避免逐账号查询。
func (r *openAIIdentityProfileRepository) ListByAccountIDs(ctx context.Context, ids []int64) (map[int64]*model.OpenAIIdentityProfile, error) {
	out := make(map[int64]*model.OpenAIIdentityProfile, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	// 与 accounts 联查：列必须逐列加 p. 前缀（name/created_at/updated_at 与
	// accounts 表同名会报 ambiguous），绑定 ID 走 jsonb 数字安全 cast（空串等
	// 非整数文本直接 ::bigint 会报错）。
	profiles, err := r.list(ctx, `SELECT `+openAIIdentityProfileQualifiedColumns()+`
 FROM accounts a
 JOIN openai_identity_profiles p
   ON p.id = CASE
     WHEN jsonb_typeof(a.extra->'openai_identity_profile_id') = 'number'
      AND (a.extra->>'openai_identity_profile_id') ~ '^[0-9]+$'
     THEN (a.extra->>'openai_identity_profile_id')::bigint
   END
 WHERE a.id = ANY($1) AND a.deleted_at IS NULL`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	for _, p := range profiles {
		out[p.ID] = p
	}
	return out, nil
}

// openAIIdentityProfileQualifiedColumns 是 p. 前缀版本的全列清单（联查用）。
func openAIIdentityProfileQualifiedColumns() string {
	cols := strings.Split(openAIIdentityProfileColumns, ",")
	qualified := make([]string, 0, len(cols))
	for _, col := range cols {
		qualified = append(qualified, "p."+strings.TrimSpace(col))
	}
	return strings.Join(qualified, ", ")
}

func openAIIdentityProfileExtraJSON(raw json.RawMessage) any {
	if len(raw) == 0 {
		// extra_json 为 NOT NULL DEFAULT '{}'，服务层写入时不填 ExtraJSON，空值必须落 '{}'。
		return "{}"
	}
	return string(raw)
}
