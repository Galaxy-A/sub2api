-- Seed TLS 指纹模板与 OpenAI 身份模板。
-- TLS: tls_fingerprint_profiles（uTLS ClientHello 参数，空字段回落 dialer 内置默认）。
-- 身份: openai_identity_profiles（originator / UA 后缀尾组 / 指纹收敛 / 绑定 TLS 模板）。
-- 幂等：ON CONFLICT (name) DO NOTHING，重复执行或已手动建过同名模板不覆盖。
-- 所有列表为十进制 uint16；扩展列表只含 dialer 可正确映射的 ID（其余浏览器
-- 私有扩展在 uTLS 中只能发空数据，暂不列入）。

-- TLS 指纹模板 --------------------------------------------------------------

-- Node.js 24.x（Claude Code 形态），dialer 内置默认同款。
-- JA3: 44f88fca027f27bab4bb08d4af15f23e
INSERT INTO tls_fingerprint_profiles (name, description, enable_grease, cipher_suites, curves, point_formats, signature_algorithms, alpn_protocols, supported_versions, key_share_groups, psk_modes, extensions)
VALUES (
    'Node.js 24.x',
    'Node.js 24.x / Claude Code 客户端握手特征（dialer 内置默认同款）。JA3 44f88fca027f27bab4bb08d4af15f23e。',
    false,
    '[4865,4866,4867,49195,49199,49196,49200,52393,52392,49161,49171,49162,49172,156,157,47,53]',
    '[29,23,24]',
    '[0]',
    '[1027,2052,1025,1283,2053,1281,2054,1537,513]',
    '["http/1.1"]',
    '[772,771]',
    '[29]',
    '[1]',
    '[0,65037,23,65281,10,11,35,16,5,13,18,51,45,43]'
)
ON CONFLICT (name) DO NOTHING;

-- Linux x64 Node.js v22.17.1，仓库 tlsfingerprint 测试对 tls.peet.ws 验证过的显式 profile。
-- JA4 cipher hash: a33745022dd6
INSERT INTO tls_fingerprint_profiles (name, description, enable_grease, cipher_suites, curves, point_formats, signature_algorithms, alpn_protocols, supported_versions, key_share_groups, psk_modes, extensions)
VALUES (
    'Node.js 22.17.1 (Linux x64)',
    'Linux x64 Node.js v22.17.1 握手特征，tlsfingerprint 测试验证过（JA4 cipher hash a33745022dd6）。',
    false,
    '[4866,4867,4865,49199,49195,49200,49196,158,49191,103,49192,107,163,159,52393,52392,52394,49327,49325,49315,49311,49245,49249,49239,49235,162,49326,49324,49314,49310,49244,49248,49238,49234,49188,106,49187,64,49162,49172,57,56,49161,49171,51,50,157,49313,49309,49233,156,49312,49308,49232,61,60,53,47,255]',
    '[29,23,30,25,24,256,257,258,259,260]',
    '[0,1,2]',
    '[1027,2052,1025,1283,2053,1281,2054,1537,513]',
    '["h2","http/1.1"]',
    '[772,771]',
    '[29,24]',
    '[1]',
    '[0,11,10,35,16,22,23,13,43,45,51]'
)
ON CONFLICT (name) DO NOTHING;

-- Chrome 120+。uTLS 侧只能映射已知扩展 ID；GREASE 与 17513/13172 等
-- 浏览器私有扩展（application_settings 等）在 uTLS 中仅能发空数据，
-- 暂不列入，扩展顺序以 tls.peet.ws 实测为准再收敛。
INSERT INTO tls_fingerprint_profiles (name, description, enable_grease, cipher_suites, curves, point_formats, signature_algorithms, alpn_protocols, supported_versions, key_share_groups, psk_modes, extensions)
VALUES (
    'Chrome 120+',
    'Chrome 120+ 桌面端握手特征（GREASE + h2）。uTLS 映射范围：17513/13172 等私有扩展暂缺，建好后以 tls.peet.ws 实测收敛。',
    true,
    '[4865,4867,4866,49196,49195,49200,49199,52393,52392]',
    '[29,23,24]',
    '[0]',
    '[1027,2052,1025,1283,2053,1281,2054,1537,513]',
    '["h2","http/1.1"]',
    '[772,771]',
    '[29]',
    '[1]',
    '[0,23,65281,10,11,35,16,5,13,18,51,45,43]'
)
ON CONFLICT (name) DO NOTHING;

-- Firefox 133+。同 Chrome，扩展只列 uTLS 可映射 ID。
INSERT INTO tls_fingerprint_profiles (name, description, enable_grease, cipher_suites, curves, point_formats, signature_algorithms, alpn_protocols, supported_versions, key_share_groups, psk_modes, extensions)
VALUES (
    'Firefox 133+',
    'Firefox 133+ 桌面端握手特征（h2 + GREASE）。uTLS 映射范围：status_request 等私有扩展暂缺，以 tls.peet.ws 实测收敛。',
    true,
    '[4865,4867,49195,49199,52393,52392,4866,49196,49200,49171,49172,49161,156,157,47,53]',
    '[29,23,24]',
    '[0]',
    '[1027,2052,1025,1283,2053,1281,2054,1537,513]',
    '["h2","http/1.1"]',
    '[772,771]',
    '[29]',
    '[1]',
    '[0,23,65281,10,11,35,16,5,13,43,45,51,18,22]'
)
ON CONFLICT (name) DO NOTHING;

-- OpenAI 身份模板 --------------------------------------------------------------
-- codex 模式 originator 只写客户端名（不带 /），UA 首段与 originator 由网关
-- 官方身份配对收口；TUI 不写尾组（尾组版本固定，auto_sync 版本变动会漂移）。
-- tls_profile_id 按模板名子查询绑定，模板缺失时为 NULL（回退不绑 TLS）。

INSERT INTO openai_identity_profiles (name, scope, identity_mode, originator, client_version, ua_suffix, ua_trailer, version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description)
VALUES (
    'Codex CLI · Windows',
    'account',
    'codex',
    'codex_cli_rs',
    '',
    ' (Windows 11; x86_64) WindowsTerminal',
    '',
    'auto_sync',
    '',
    'off',
    '',
    (SELECT id FROM tls_fingerprint_profiles WHERE name = 'Chrome 120+'),
    'Codex CLI Windows 形态，绑定 Chrome TLS 指纹。'
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO openai_identity_profiles (name, scope, identity_mode, originator, client_version, ua_suffix, ua_trailer, version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description)
VALUES (
    'Codex CLI · Ubuntu',
    'account',
    'codex',
    'codex_cli_rs',
    '',
    ' (Ubuntu 22.4.0; x86_64) xterm-256color',
    '',
    'auto_sync',
    '',
    'off',
    '',
    (SELECT id FROM tls_fingerprint_profiles WHERE name = 'Node.js 24.x'),
    'Codex CLI Ubuntu 形态，与 Built-in Codex Identity 同 UA 后缀，绑定 Node.js 24 TLS 指纹。'
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO openai_identity_profiles (name, scope, identity_mode, originator, client_version, ua_suffix, ua_trailer, version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description)
VALUES (
    'Codex TUI · macOS',
    'account',
    'codex',
    'codex-tui',
    '',
    ' (macOS 15.3; arm64) iTerm2',
    '',
    'auto_sync',
    '',
    'device',
    '',
    (SELECT id FROM tls_fingerprint_profiles WHERE name = 'Firefox 133+'),
    'Codex TUI · macOS 形态（出站由网关归一为 codex_cli_rs 以规避上游 TUI 降载，保留 macOS iTerm2 后缀），设备级指纹收敛，绑定 Firefox TLS 指纹。'
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO openai_identity_profiles (name, scope, identity_mode, originator, client_version, ua_suffix, ua_trailer, version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description)
VALUES (
    'Codex VSCode',
    'account',
    'codex',
    'codex_vscode',
    '',
    ' (Windows 11; x86_64) vscode',
    '',
    'auto_sync',
    '',
    'off',
    '',
    (SELECT id FROM tls_fingerprint_profiles WHERE name = 'Chrome 120+'),
    'Codex VSCode/Cursor 扩展形态，绑定 Chrome TLS 指纹。Copilot 集成模式可另建 codex_vscode_copilot 变体。'
)
ON CONFLICT (name) DO NOTHING;

INSERT INTO openai_identity_profiles (name, scope, identity_mode, originator, client_version, ua_suffix, ua_trailer, version_source, device_id, fingerprint_mode, identity_namespace, tls_profile_id, description)
VALUES (
    '私有 Codex 客户端',
    'account',
    'custom',
    'acme-codex',
    '1.4.2',
    '',
    '',
    'manual',
    '',
    'device',
    '',
    (SELECT id FROM tls_fingerprint_profiles WHERE name = 'Node.js 24.x'),
    'custom 模式私有客户端：originator 为客户端名（出站拼为 acme-codex/1.4.2 前缀），manual 冻结 client_version 供 version 头出口，设备级指纹收敛。'
)
ON CONFLICT (name) DO NOTHING;
