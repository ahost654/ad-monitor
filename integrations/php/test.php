<?php
declare(strict_types=1);

require __DIR__ . '/atm-monitor.php';

// 1. Fail-safe on unreachable endpoint
$res = atm_monitor('http://127.0.0.1:59999', 'ck_test', 'cs_test', [
    'timeout' => 0.3,
    'auto_redirect' => false,
    'page_url' => 'https://example.com/landing',
]);
if ($res['redirect'] !== false || $res['access_denied'] !== false || $res['reason'] !== 'fallback') {
    fwrite(STDERR, "Expected fail-safe fallback on unreachable API\n");
    exit(1);
}

// 2. Fail-safe on missing credentials
$resEmpty = atm_monitor('', '', '', ['auto_redirect' => false]);
if ($resEmpty['redirect'] !== false || $resEmpty['access_denied'] !== false) {
    fwrite(STDERR, "Expected fail-safe fallback on empty config\n");
    exit(1);
}

// 3. URL validator rejects non-http schemes
if (atm_is_valid_http_url('javascript:alert(1)') || !atm_is_valid_http_url('https://dest.example.com/path')) {
    fwrite(STDERR, "URL validation check failed\n");
    exit(1);
}

// 4. Access-denied HTML renders safely with escaped text and support link
$html = atm_render_access_denied_html(
    '<script>alert(1)</script>Blocked proxy',
    'Block Proxy Subdir',
    'inc-1234',
    'https://platform.example.com/access-denied?ref=inc-1234'
);
if (strpos($html, '<script>') !== false || strpos($html, '403 · Access Denied') === false || strpos($html, 'inc-1234') === false) {
    fwrite(STDERR, "Access denied HTML escaping/content check failed\n");
    exit(1);
}

// 5. Visitor IP collection and trusted-proxy anti-spoofing
$_SERVER['REMOTE_ADDR'] = '198.51.100.44';
$_SERVER['HTTP_X_FORWARDED_FOR'] = '66.249.66.1';
if (atm_detect_visitor_ip() !== '198.51.100.44') {
    fwrite(STDERR, "Expected public non-proxy REMOTE_ADDR to ignore spoofed XFF\n");
    exit(1);
}

$_SERVER['REMOTE_ADDR'] = '127.0.0.1';
$_SERVER['HTTP_X_FORWARDED_FOR'] = '66.249.66.1, 203.0.113.77';
if (atm_detect_visitor_ip() !== '203.0.113.77') {
    fwrite(STDERR, "Expected right-most untrusted IP behind trusted local proxy\n");
    exit(1);
}

$_SERVER['REMOTE_ADDR'] = '::ffff:10.0.0.5';
$_SERVER['HTTP_X_FORWARDED_FOR'] = '66.249.66.1, 10.0.0.8';
if (atm_detect_visitor_ip() !== '66.249.66.1') {
    fwrite(STDERR, "Expected real visitor IP past internal hops\n");
    exit(1);
}

echo "php integration checks passed\n";
