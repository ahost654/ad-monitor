<?php
declare(strict_types=1);

/**
 * Adflux / Ad Traffic Monitor — Permitted Transparent Routing, Bot Protection & Access Control.
 *
 * Fail-safe behavior:
 * If the campaign is paused, the subscription expires, the platform is unreachable,
 * the request times out, or an unexpected response occurs, this helper returns
 * without interrupting the original website.
 *
 * Access-denied behavior:
 * When a visitor matches an active security rule, IP blocklist, or rate limit,
 * an explicit HTTP 403 Access Denied page is displayed with the denial reason,
 * incident reference, and a link to submit a false-positive support ticket.
 */
if (!function_exists('atm_monitor')) {
    /**
     * @return array{
     *   redirect: bool,
     *   access_denied: bool,
     *   destination: string,
     *   reason: string,
     *   denial_reason?: string,
     *   matched_rule_name?: string,
     *   incident_id?: string,
     *   support_url?: string
     * }
     */
    function atm_monitor(
        string $apiBase,
        string $keyId,
        string $secret,
        array $options = []
    ): array {
        $fallback = [
            'redirect' => false,
            'access_denied' => false,
            'destination' => '',
            'reason' => 'fallback',
        ];
        $apiBase = rtrim(trim($apiBase), '/');
        if ($apiBase === '' || $keyId === '' || $secret === '') {
            return $fallback;
        }

        $timeoutSeconds = isset($options['timeout']) ? (float) $options['timeout'] : 2.0;
        if ($timeoutSeconds <= 0 || $timeoutSeconds > 5.0) {
            $timeoutSeconds = 2.0;
        }
        $autoRedirect = $options['auto_redirect'] ?? true;
        $autoDeny = $options['auto_deny'] ?? $autoRedirect;

        $pageUrl = $options['page_url'] ?? atm_current_page_url();
        $requestPath = $options['request_path'] ?? atm_current_request_path($pageUrl);
        $userAgent = $options['user_agent'] ?? (string) ($_SERVER['HTTP_USER_AGENT'] ?? '');
        $country = $options['country'] ?? atm_detect_country();
        $visitorIp = atm_detect_visitor_ip($options);
        $proxyHeaders = $options['headers'] ?? atm_collect_proxy_headers();

        $bodyData = [
            'type' => 'visit',
            'page_url' => $pageUrl,
            'request_path' => $requestPath,
            'user_agent' => substr($userAgent, 0, 512),
            'country' => $country,
            'visitor_ip' => $visitorIp,
        ];
        if (is_array($proxyHeaders) && !empty($proxyHeaders)) {
            $bodyData['headers'] = $proxyHeaders;
        }

        $payload = json_encode($bodyData, JSON_UNESCAPED_SLASHES);
        if (!is_string($payload)) {
            return $fallback;
        }

        $timestamp = (string) time();
        $signature = hash_hmac('sha256', $timestamp . '.' . $payload, $secret);
        $endpoint = $apiBase . '/api/v1/integrations/events';

        $responseBody = atm_post_json($endpoint, $payload, [
            'Content-Type: application/json',
            'Accept: application/json',
            'X-ATM-Key: ' . $keyId,
            'X-ATM-Timestamp: ' . $timestamp,
            'X-ATM-Signature: ' . $signature,
        ], $timeoutSeconds);

        if ($responseBody === null) {
            return $fallback;
        }

        $decoded = json_decode($responseBody, true);
        if (!is_array($decoded) || !isset($decoded['data']) || !is_array($decoded['data'])) {
            return $fallback;
        }

        $data = $decoded['data'];
        $redirect = !empty($data['redirect']);
        $accessDenied = !empty($data['access_denied']);
        $destination = isset($data['destination']) && is_string($data['destination']) ? $data['destination'] : '';
        $reason = isset($data['reason']) && is_string($data['reason']) ? $data['reason'] : 'unknown';
        $denialReason = isset($data['denial_reason']) && is_string($data['denial_reason']) ? $data['denial_reason'] : '';
        $matchedRuleName = isset($data['matched_rule_name']) && is_string($data['matched_rule_name']) ? $data['matched_rule_name'] : '';
        $incidentId = isset($data['incident_id']) && is_string($data['incident_id']) ? $data['incident_id'] : '';
        $supportUrl = isset($data['support_url']) && is_string($data['support_url']) ? $data['support_url'] : ($apiBase . '/access-denied');

        if ($accessDenied) {
            if ($autoDeny && !headers_sent()) {
                http_response_code(403);
                header('Content-Type: text/html; charset=UTF-8');
                header('Cache-Control: no-store');
                header('X-Robots-Tag: noindex, nofollow');
                echo atm_render_access_denied_html($denialReason !== '' ? $denialReason : $reason, $matchedRuleName, $incidentId, $supportUrl);
                exit;
            }
            return [
                'redirect' => false,
                'access_denied' => true,
                'http_status' => 403,
                'destination' => '',
                'reason' => $reason,
                'denial_reason' => $denialReason,
                'matched_rule_name' => $matchedRuleName,
                'incident_id' => $incidentId,
                'support_url' => $supportUrl,
            ];
        }

        if (!$redirect || !atm_is_valid_http_url($destination)) {
            return [
                'redirect' => false,
                'access_denied' => false,
                'destination' => '',
                'reason' => $reason,
            ];
        }

        if ($autoRedirect && !headers_sent()) {
            header('Cache-Control: no-store');
            header('Location: ' . $destination, true, 302);
            exit;
        }

        return [
            'redirect' => true,
            'access_denied' => false,
            'destination' => $destination,
            'reason' => $reason,
        ];
    }
}

if (!function_exists('atm_current_page_url')) {
    function atm_current_page_url(): string
    {
        $host = (string) ($_SERVER['HTTP_HOST'] ?? '');
        if ($host === '') {
            return '';
        }
        $https = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off')
            || (isset($_SERVER['SERVER_PORT']) && (int) $_SERVER['SERVER_PORT'] === 443)
            || (isset($_SERVER['HTTP_X_FORWARDED_PROTO']) && strtolower((string) $_SERVER['HTTP_X_FORWARDED_PROTO']) === 'https');
        $scheme = $https ? 'https' : 'http';
        $uri = (string) ($_SERVER['REQUEST_URI'] ?? '/');
        return $scheme . '://' . $host . $uri;
    }
}

if (!function_exists('atm_current_request_path')) {
    function atm_current_request_path(string $pageUrl = ''): string
    {
        $uri = (string) ($_SERVER['REQUEST_URI'] ?? '');
        if ($uri === '' && $pageUrl !== '') {
            $parsed = parse_url($pageUrl, PHP_URL_PATH);
            return is_string($parsed) && $parsed !== '' ? $parsed : '/';
        }
        $parsed = parse_url($uri, PHP_URL_PATH);
        return is_string($parsed) && $parsed !== '' ? $parsed : '/';
    }
}

if (!function_exists('atm_normalize_ip')) {
    function atm_normalize_ip(string $raw): string
    {
        $val = trim($raw);
        if ($val === '') {
            return '';
        }
        if ($val[0] === '[' && strpos($val, ']') !== false) {
            $end = strpos($val, ']');
            if ($end !== false) {
                $val = substr($val, 1, $end - 1);
            }
        } elseif (substr_count($val, ':') === 1 && strpos($val, '.') !== false) {
            [$host] = explode(':', $val, 2);
            $val = $host;
        }
        $packed = @inet_pton($val);
        if ($packed === false) {
            return '';
        }
        // Unmap IPv4-mapped IPv6 (::ffff:a.b.c.d) to canonical IPv4 string.
        if (strlen($packed) === 16 && substr($packed, 0, 12) === str_repeat("\x00", 10) . "\xff\xff") {
            $v4 = @inet_ntop(substr($packed, 12, 4));
            return is_string($v4) ? $v4 : '';
        }
        $norm = @inet_ntop($packed);
        return is_string($norm) ? $norm : '';
    }
}

if (!function_exists('atm_ip_in_cidr')) {
    function atm_ip_in_cidr(string $ip, string $cidr): bool
    {
        $cidr = trim($cidr);
        if ($cidr === '') {
            return false;
        }
        if (strpos($cidr, '/') === false) {
            return atm_normalize_ip($ip) !== '' && atm_normalize_ip($ip) === atm_normalize_ip($cidr);
        }
        [$subnet, $bitsStr] = explode('/', $cidr, 2);
        if (!ctype_digit($bitsStr)) {
            return false;
        }
        $ipBin = @inet_pton(atm_normalize_ip($ip));
        $netBin = @inet_pton(atm_normalize_ip($subnet));
        if ($ipBin === false || $netBin === false || strlen($ipBin) !== strlen($netBin)) {
            return false;
        }
        $maxBits = strlen($ipBin) * 8;
        $bits = (int) $bitsStr;
        if ($bits < 0 || $bits > $maxBits) {
            return false;
        }
        $fullBytes = intdiv($bits, 8);
        $remBits = $bits % 8;
        if ($fullBytes > 0 && substr($ipBin, 0, $fullBytes) !== substr($netBin, 0, $fullBytes)) {
            return false;
        }
        if ($remBits > 0) {
            $mask = (0xff << (8 - $remBits)) & 0xff;
            if ((ord($ipBin[$fullBytes]) & $mask) !== (ord($netBin[$fullBytes]) & $mask)) {
                return false;
            }
        }
        return true;
    }
}

if (!function_exists('atm_ip_in_cidrs')) {
    /**
     * @param list<string> $cidrs
     */
    function atm_ip_in_cidrs(string $ip, array $cidrs): bool
    {
        foreach ($cidrs as $cidr) {
            if (is_string($cidr) && atm_ip_in_cidr($ip, $cidr)) {
                return true;
            }
        }
        return false;
    }
}

if (!function_exists('atm_detect_visitor_ip')) {
    /**
     * Resolves the real visitor IP safely. Forwarding headers are only inspected when
     * REMOTE_ADDR belongs to a trusted proxy CIDR (defaults to local/private reverse proxies).
     */
    function atm_detect_visitor_ip(array $options = []): string
    {
        if (!empty($options['visitor_ip']) && is_string($options['visitor_ip'])) {
            $explicit = atm_normalize_ip($options['visitor_ip']);
            if ($explicit !== '') {
                return $explicit;
            }
        }

        $remoteAddr = atm_normalize_ip((string) ($_SERVER['REMOTE_ADDR'] ?? ''));
        $defaultTrusted = [
            '127.0.0.0/8',
            '10.0.0.0/8',
            '172.16.0.0/12',
            '192.168.0.0/16',
            '169.254.0.0/16',
            '::1/128',
            'fc00::/7',
            'fe80::/10',
        ];
        $trustedCidrs = $defaultTrusted;
        if (!empty($options['trusted_proxies']) && is_array($options['trusted_proxies'])) {
            $trustedCidrs = array_values(array_filter($options['trusted_proxies'], 'is_string'));
        }

        $trustHeaders = !empty($options['trust_proxy_headers'])
            || ($remoteAddr !== '' && atm_ip_in_cidrs($remoteAddr, $trustedCidrs));

        if (!$trustHeaders) {
            return $remoteAddr;
        }

        if (!empty($_SERVER['HTTP_X_FORWARDED_FOR']) && is_string($_SERVER['HTTP_X_FORWARDED_FOR'])) {
            $parts = explode(',', $_SERVER['HTTP_X_FORWARDED_FOR']);
            $hops = [];
            foreach ($parts as $part) {
                $norm = atm_normalize_ip($part);
                if ($norm !== '') {
                    $hops[] = $norm;
                }
            }
            if (!empty($hops)) {
                for ($i = count($hops) - 1; $i >= 0; $i--) {
                    if (!atm_ip_in_cidrs($hops[$i], $trustedCidrs)) {
                        return $hops[$i];
                    }
                }
                return $hops[0];
            }
        }

        foreach (['HTTP_CF_CONNECTING_IP', 'HTTP_TRUE_CLIENT_IP', 'HTTP_X_REAL_IP'] as $key) {
            if (!empty($_SERVER[$key]) && is_string($_SERVER[$key])) {
                $norm = atm_normalize_ip($_SERVER[$key]);
                if ($norm !== '') {
                    return $norm;
                }
            }
        }

        if (!empty($_SERVER['HTTP_FORWARDED']) && is_string($_SERVER['HTTP_FORWARDED'])) {
            $entries = explode(',', $_SERVER['HTTP_FORWARDED']);
            for ($i = count($entries) - 1; $i >= 0; $i--) {
                if (preg_match('/for=("?)([^";,\s]+)\1/i', $entries[$i], $m)) {
                    $norm = atm_normalize_ip($m[2]);
                    if ($norm !== '' && !atm_ip_in_cidrs($norm, $trustedCidrs)) {
                        return $norm;
                    }
                }
            }
        }

        return $remoteAddr;
    }
}

if (!function_exists('atm_collect_proxy_headers')) {
    /**
     * Collects standard forwarding and proxy indicator headers for server-side proxy detection.
     *
     * @return array<string, string>
     */
    function atm_collect_proxy_headers(): array
    {
        $map = [
            'HTTP_VIA' => 'Via',
            'HTTP_FORWARDED' => 'Forwarded',
            'HTTP_PROXY_CONNECTION' => 'Proxy-Connection',
            'HTTP_X_PROXY_ID' => 'X-Proxy-ID',
            'HTTP_X_FORWARDED_FOR' => 'X-Forwarded-For',
            'HTTP_X_FORWARDED_HOST' => 'X-Forwarded-Host',
        ];
        $headers = [];
        foreach ($map as $serverKey => $headerName) {
            if (!empty($_SERVER[$serverKey]) && is_string($_SERVER[$serverKey])) {
                $val = trim(substr($_SERVER[$serverKey], 0, 512));
                if ($val !== '') {
                    $headers[$headerName] = $val;
                }
            }
        }
        return $headers;
    }
}

if (!function_exists('atm_detect_country')) {
    function atm_detect_country(): string
    {
        foreach (['HTTP_CF_IPCOUNTRY', 'HTTP_CLOUDFRONT_VIEWER_COUNTRY', 'HTTP_X_COUNTRY_CODE'] as $key) {
            if (!empty($_SERVER[$key]) && is_string($_SERVER[$key])) {
                $code = strtoupper(trim($_SERVER[$key]));
                if (strlen($code) === 2 && ctype_alpha($code)) {
                    return $code;
                }
            }
        }
        return '';
    }
}

if (!function_exists('atm_render_access_denied_html')) {
    function atm_render_access_denied_html(string $reason, string $ruleName, string $incidentId, string $supportUrl): string
    {
        $esc = static fn(string $v): string => htmlspecialchars($v, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
        $safeReason = $esc($reason !== '' ? $reason : 'Access restricted by website security policy.');
        $safeRule = $ruleName !== '' ? '<p><strong>Security Policy:</strong> ' . $esc($ruleName) . '</p>' : '';
        $safeRef = $incidentId !== '' ? '<p><strong>Reference ID:</strong> <code>' . $esc($incidentId) . '</code></p>' : '';
        $safeUrl = atm_is_valid_http_url($supportUrl) ? $esc($supportUrl) : '#';

        return '<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>403 Access Denied</title>'
            . '<style>body{margin:0;background:#0C0E12;color:#F8FAFC;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;display:flex;min-height:100vh;align-items:center;justify-content:center;padding:24px;}'
            . '.card{max-width:520px;width:100%;background:#151922;border:1px solid #303644;border-radius:12px;padding:28px;box-sizing:border-box;}'
            . '.badge{display:inline-block;padding:4px 10px;border-radius:6px;background:rgba(239,68,68,.15);color:#F87171;font-size:12px;font-weight:600;margin-bottom:14px;}'
            . 'h1{margin:0 0 10px;font-size:22px;font-weight:600;}p{margin:8px 0;color:#CBD5E1;font-size:14px;line-height:1.5;}'
            . 'code{background:#1C202B;padding:2px 6px;border-radius:4px;font-size:12px;color:#F8FAFC;}'
            . '.btn{display:inline-block;margin-top:18px;padding:10px 16px;border-radius:8px;background:#6366F1;color:#fff;text-decoration:none;font-size:14px;font-weight:500;}'
            . '.btn:hover{background:#4F46E5;}</style></head><body><main class="card">'
            . '<span class="badge">403 · Access Denied</span>'
            . '<h1>Access to this page has been restricted</h1>'
            . '<p>' . $safeReason . '</p>'
            . $safeRule
            . $safeRef
            . '<p>If you believe this restriction was triggered in error (false positive), please submit a support ticket with your Reference ID.</p>'
            . '<a class="btn" href="' . $safeUrl . '">Report False Positive / Submit Support Ticket</a>'
            . '</main></body></html>';
    }
}

if (!function_exists('atm_is_valid_http_url')) {
    function atm_is_valid_http_url(string $url): bool
    {
        $parts = parse_url($url);
        if (!is_array($parts) || empty($parts['scheme']) || empty($parts['host'])) {
            return false;
        }
        $scheme = strtolower((string) $parts['scheme']);
        return $scheme === 'http' || $scheme === 'https';
    }
}

if (!function_exists('atm_post_json')) {
    function atm_post_json(string $url, string $body, array $headers, float $timeout): ?string
    {
        if (function_exists('curl_init')) {
            $ch = curl_init($url);
            if ($ch === false) {
                return null;
            }
            $timeoutMs = max(200, (int) round($timeout * 1000));
            curl_setopt_array($ch, [
                CURLOPT_POST => true,
                CURLOPT_POSTFIELDS => $body,
                CURLOPT_HTTPHEADER => $headers,
                CURLOPT_RETURNTRANSFER => true,
                CURLOPT_CONNECTTIMEOUT_MS => min(1000, $timeoutMs),
                CURLOPT_TIMEOUT_MS => $timeoutMs,
                CURLOPT_PROTOCOLS => CURLPROTO_HTTP | CURLPROTO_HTTPS,
                CURLOPT_MAXREDIRS => 0,
            ]);
            $result = curl_exec($ch);
            $status = (int) curl_getinfo($ch, CURLINFO_RESPONSE_CODE);
            curl_close($ch);
            if (!is_string($result) || $status < 200 || $status >= 300) {
                return null;
            }
            return $result;
        }

        $ctx = stream_context_create([
            'http' => [
                'method' => 'POST',
                'header' => implode("\r\n", $headers),
                'content' => $body,
                'timeout' => $timeout,
                'ignore_errors' => true,
            ],
        ]);
        $result = @file_get_contents($url, false, $ctx);
        if (!is_string($result)) {
            return null;
        }
        return $result;
    }
}
