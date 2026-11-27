package com.auralis.notification.web;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockFilterChain;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

class MetricsTokenFilterTest {

    int status(String token, String path, String auth) throws Exception {
        MockHttpServletRequest req = new MockHttpServletRequest("GET", path);
        if (auth != null) {
            req.addHeader("Authorization", auth);
        }
        MockHttpServletResponse res = new MockHttpServletResponse();
        new MetricsTokenFilter(token).doFilter(req, res, new MockFilterChain());
        return res.getStatus();
    }

    @Test
    void requiresTheTokenOnMetricsOnly() throws Exception {
        assertThat(status("scrape-me", "/metrics", null)).isEqualTo(401);
        assertThat(status("scrape-me", "/metrics", "Bearer wrong")).isEqualTo(401);
        assertThat(status("scrape-me", "/metrics", "Bearer scrape-me")).isEqualTo(200);
        assertThat(status("scrape-me", "/health", null)).isEqualTo(200);
    }

    @Test
    void staysOpenWithoutAToken() throws Exception {
        assertThat(status("", "/metrics", null)).isEqualTo(200);
    }
}
