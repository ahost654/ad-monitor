<?php
declare(strict_types=1);

/**
 * Ad Traffic Monitor — Permitted Transparent Routing & Analytics Integration.
 *
 * Fail-safe behavior:
 * If the campaign is paused, the subscription expires, the platform is unreachable,
 * the request times out, or an unexpected response occurs, this helper returns
 * without interrupting the original website.
 */
if (!function_exists('atm_monitor')) {
    /**
     * @return array{redirect: bool, destination: string, reason: string}
     */
    function atm_monitor(
        string $apiBase,
        string $keyId,
        string $secret,
        array $options = []
    ): array {
        $fallback = ['redirect' => false, 'destination' => '', 'reason' => 'fallback'];
        $apiBase = rtrim(trim($apiBase), '/');
        if ($apiBase === '' || $keyId === '' || $secret === '') {
            return $fallback;
        }

        $timeoutSeconds = isset($options['timeout']) ? (float) $options['timeout'] : 2.0;
        if ($timeoutSeconds <= 0 || $timeoutSeconds > 5.0) {
            $timeoutSeconds = 2.0;
        }
        $autoRedirect = $options['auto_redirect'] ?? true;

        $pageUrl = $options['page_url'] ?? atm_current_page_url();
        $userAgent = $options['user_agent'] ?? (string) ($_SERVER['HTTP_USER_AGENT'] ?? '');
        $country = $options['country'] ?? atm_detect_country();

        $payload = json_encode([
            'type' => 'visit',
            'page_url' => $pageUrl,
            'user_agent' => substr($userAgent, 0, 512),
            'country' => $country,
        ], JSON_UNESCAPED_SLASHES);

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
        $destination = isset($data['destination']) && is_string($data['destination']) ? $data['destination'] : '';
        $reason = isset($data['reason']) && is_string($data['reason']) ? $data['reason'] : 'unknown';

        if (!$redirect || !atm_is_valid_http_url($destination)) {
            return ['redirect' => false, 'destination' => '', 'reason' => $reason];
        }

        if ($autoRedirect && !headers_sent()) {
            header('Cache-Control: no-store');
            header('Location: ' . $destination, true, 302);
            exit;
        }

        return ['redirect' => true, 'destination' => $destination, 'reason' => $reason];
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
