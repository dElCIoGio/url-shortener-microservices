package com.github.delciogio.apigateway.web.controllers;


import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.ApiException;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.model.CreateShortUrlRequest;
import com.github.delciogio.apigateway.web.handlers.URLShortenerHandler;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.net.URI;

@RestController
@RequestMapping("/url")
public class URLShortenerController {

    private final URLShortenerHandler shortenerHandler;

    public URLShortenerController(URLShortenerHandler shortenerHandler) {
        this.shortenerHandler = shortenerHandler;
    }

    @GetMapping
    public String url() {
        return "Hello World";
    }

    @PostMapping
    public ResponseEntity<?> createShortLink(@RequestBody CreateShortUrlRequest request) throws ApiException {
        return ResponseEntity.ok(getBaseUrl() + "/" + shortenerHandler.createShortLink(request));
    }

    @GetMapping("/{code}")
    public ResponseEntity<?> getShortLink(@PathVariable String code) throws ApiException {

        String destination = (String) shortenerHandler.getShortLink(code);
        return ResponseEntity
                .status(302) // 302
                .location(URI.create(destination))
                .build();
    }

    private String getBaseUrl() {
        return "http://localhost:8080/url";
    }

}
