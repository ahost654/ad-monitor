-- +goose Up
INSERT INTO security_rules (
    id, campaign_id, name, description, action, logic_operator, conditions, priority, enabled, denial_reason
)
VALUES
    (
        '00000000-0000-4000-8000-000000000101',
        NULL,
        'Unsupported Device',
        'Template policy for services compatible exclusively with mobile and tablet devices. Enable only when service compatibility requires restricting other device classes.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"device","operator":"not_in","values":["mobile","tablet"]}]}'::jsonb,
        100,
        false,
        'Access is restricted to supported mobile and tablet devices for service compatibility.'
    ),
    (
        '00000000-0000-4000-8000-000000000102',
        NULL,
        'India Service Availability',
        'Template regional availability policy restricting access outside India (IN) via local GeoIP detection. Enable only where regional availability requires it.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"country","operator":"neq","value":"IN"}]}'::jsonb,
        110,
        false,
        'This service is only available in India (IN).'
    ),
    (
        '00000000-0000-4000-8000-000000000103',
        NULL,
        'Missing User-Agent',
        'Template policy denying requests that omit the HTTP User-Agent header.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"is_empty_ua","operator":"eq","value":"true"}]}'::jsonb,
        120,
        false,
        'Requests without a valid User-Agent header are restricted by security policy.'
    ),
    (
        '00000000-0000-4000-8000-000000000104',
        NULL,
        'Suspicious User-Agent',
        'Template policy denying requests matching configured suspicious User-Agent detection rules.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"is_suspicious_ua","operator":"eq","value":"true"}]}'::jsonb,
        130,
        false,
        'Request matched a configured suspicious User-Agent security rule.'
    ),
    (
        '00000000-0000-4000-8000-000000000105',
        NULL,
        'Proxy Restriction',
        'Template policy denying requests detected from known proxy/anonymizer CIDRs or explicit proxy forwarding headers.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"}]}'::jsonb,
        140,
        false,
        'Access via anonymous proxies or relay networks is restricted.'
    ),
    (
        '00000000-0000-4000-8000-000000000106',
        NULL,
        'Suspicious Proxy Request',
        'Template policy denying requests combining proxy indicators and suspicious User-Agent signals.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"},{"field":"is_suspicious_ua","operator":"eq","value":"true"}]}'::jsonb,
        150,
        false,
        'Request matched both proxy and suspicious User-Agent security conditions.'
    ),
    (
        '00000000-0000-4000-8000-000000000107',
        NULL,
        'Unidentified Proxy Request',
        'Template policy denying proxied requests that also lack a User-Agent header.',
        'deny',
        'AND',
        '{"operator":"AND","conditions":[{"field":"is_proxy","operator":"eq","value":"true"},{"field":"is_empty_ua","operator":"eq","value":"true"}]}'::jsonb,
        160,
        false,
        'Proxied requests without a User-Agent header are restricted.'
    ),
    (
        '00000000-0000-4000-8000-000000000108',
        NULL,
        'Suspicious Client',
        'Template OR policy denying requests matching either a configured suspicious User-Agent rule or an empty User-Agent header.',
        'deny',
        'OR',
        '{"operator":"OR","conditions":[{"field":"is_suspicious_ua","operator":"eq","value":"true"},{"field":"is_empty_ua","operator":"eq","value":"true"}]}'::jsonb,
        170,
        false,
        'Client User-Agent failed security validation (empty or suspicious pattern).'
    )
ON CONFLICT (id) DO NOTHING;

-- +goose Down
DELETE FROM security_rules
WHERE id IN (
    '00000000-0000-4000-8000-000000000101',
    '00000000-0000-4000-8000-000000000102',
    '00000000-0000-4000-8000-000000000103',
    '00000000-0000-4000-8000-000000000104',
    '00000000-0000-4000-8000-000000000105',
    '00000000-0000-4000-8000-000000000106',
    '00000000-0000-4000-8000-000000000107',
    '00000000-0000-4000-8000-000000000108'
);
