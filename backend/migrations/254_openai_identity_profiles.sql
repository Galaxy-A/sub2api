-- OpenAI 客户端身份伪装模板（identity profile）。
-- 两级作用域：global（全局默认，唯一生效者）与 account（账号绑定，单账号唯一绑定）。
-- 账号侧绑定存 accounts.extra.openai_identity_profile_id（单值），
-- 全局侧唯一默认由部分唯一索引保证。
CREATE TABLE IF NOT EXISTS openai_identity_profiles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    scope VARCHAR(16) NOT NULL DEFAULT 'account',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    is_builtin BOOLEAN NOT NULL DEFAULT FALSE,
    identity_mode VARCHAR(16) NOT NULL DEFAULT 'codex',
    originator VARCHAR(64) NOT NULL DEFAULT '',
    client_version VARCHAR(64) NOT NULL DEFAULT '',
    ua_suffix VARCHAR(256) NOT NULL DEFAULT '',
    ua_trailer VARCHAR(256) NOT NULL DEFAULT '',
    version_source VARCHAR(16) NOT NULL DEFAULT 'auto_sync',
    device_id VARCHAR(128) NOT NULL DEFAULT '',
    fingerprint_mode VARCHAR(16) NOT NULL DEFAULT 'off',
    identity_namespace VARCHAR(64) NOT NULL DEFAULT '',
    tls_profile_id BIGINT NULL,
    description TEXT NOT NULL DEFAULT '',
    extra_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_openai_identity_profile_name UNIQUE (name),
    CONSTRAINT ck_openai_identity_profile_scope CHECK (scope IN ('global', 'account')),
    CONSTRAINT ck_openai_identity_profile_mode CHECK (identity_mode IN ('codex', 'custom')),
    CONSTRAINT ck_openai_identity_profile_version_source CHECK (version_source IN ('manual', 'auto_sync', 'builtin')),
    CONSTRAINT ck_openai_identity_profile_fingerprint CHECK (fingerprint_mode IN ('off', 'device', 'session', 'full'))
);

-- 全局默认唯一：同一时刻只允许一个 scope='global' 且 is_default 的模板。
CREATE UNIQUE INDEX IF NOT EXISTS uq_openai_identity_profile_global_default
    ON openai_identity_profiles (is_default)
    WHERE scope = 'global' AND is_default = TRUE;

CREATE INDEX IF NOT EXISTS idx_openai_identity_profile_scope
    ON openai_identity_profiles (scope, is_default);

COMMENT ON TABLE openai_identity_profiles IS 'OpenAI 客户端身份伪装模板池：global 为全局默认，account 由账号 extra 单值绑定';
COMMENT ON COLUMN openai_identity_profiles.is_default IS '全局默认模板标记（仅 scope=global 有效，部分唯一索引保证唯一）';
COMMENT ON COLUMN openai_identity_profiles.is_builtin IS '内置模板标记：Built-in Codex Identity 由启动导入幂等创建，不可删除';
COMMENT ON COLUMN openai_identity_profiles.version_source IS '版本来源：manual 冻结 client_version；auto_sync 实时读版本链；builtin 编译期常量';
COMMENT ON COLUMN openai_identity_profiles.fingerprint_mode IS 'Codex 指纹收敛模式，覆盖账号 extra 的 codex_fingerprint_mode';
COMMENT ON COLUMN openai_identity_profiles.identity_namespace IS '账号身份命名空间覆写（留空按账号凭据自动派生）';
COMMENT ON COLUMN openai_identity_profiles.tls_profile_id IS '可选绑定的 TLS 指纹模板（引用 tls_fingerprint_profiles.id）';
