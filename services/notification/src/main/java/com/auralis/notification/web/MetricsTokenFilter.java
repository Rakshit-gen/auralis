package com.auralis.notification.web;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

/**
 * When METRICS_TOKEN is set, /metrics requires "Authorization: Bearer
 * <token>", as on the Go and Python services. Unset leaves it open.
 */
@Component
public class MetricsTokenFilter extends OncePerRequestFilter {

    private final byte[] want;

    public MetricsTokenFilter(@Value("${METRICS_TOKEN:}") String token) {
        this.want = token.isEmpty() ? null : ("Bearer " + token).getBytes(StandardCharsets.UTF_8);
    }

    @Override
    protected boolean shouldNotFilter(HttpServletRequest req) {
        return want == null || !req.getRequestURI().equals("/metrics");
    }

    @Override
    protected void doFilterInternal(HttpServletRequest req, HttpServletResponse res, FilterChain chain)
            throws ServletException, IOException {
        String got = req.getHeader("Authorization");
        if (got == null || !MessageDigest.isEqual(got.getBytes(StandardCharsets.UTF_8), want)) {
            res.setStatus(HttpServletResponse.SC_UNAUTHORIZED);
            return;
        }
        chain.doFilter(req, res);
    }
}
