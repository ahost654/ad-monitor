<?php
declare(strict_types=1);

require __DIR__ . '/atm-monitor.php';

// 1. Fail-safe on unreachable endpoint
$res = atm_monitor('http://127.0.0.1:59999', 'ck_test', 'cs_test', [
    'timeout' => 0.3,
    'auto_redirect' => false,
    'page_url' => 'https://example.com/landing',
]);
if ($res['redirect'] !== false || $res['reason'] !== 'fallback') {
    fwrite(STDERR, "Expected fail-safe fallback on unreachable API\n");
    exit(1);
}

// 2. Fail-safe on missing credentials
$resEmpty = atm_monitor('', '', '', ['auto_redirect' => false]);
if ($resEmpty['redirect'] !== false) {
    fwrite(STDERR, "Expected fail-safe fallback on empty config\n");
    exit(1);
}

// 3. URL validator rejects non-http schemes
if (atm_is_valid_http_url('javascript:alert(1)') || !atm_is_valid_http_url('https://dest.example.com/path')) {
    fwrite(STDERR, "URL validation check failed\n");
    exit(1);
}

echo "php integration checks passed\n";
