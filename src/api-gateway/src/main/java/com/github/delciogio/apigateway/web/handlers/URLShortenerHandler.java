package com.github.delciogio.apigateway.web.handlers;


import com.github.delciogio.apigateway.infrastructure.URLShortenerClient;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.ApiException;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.model.CreateShortUrlRequest;
import org.springframework.stereotype.Service;

@Service
public class URLShortenerHandler {

    private final URLShortenerClient shortenerClient;

    public URLShortenerHandler(URLShortenerClient shortenerClient) {
        this.shortenerClient = shortenerClient;
    }

    public Object createShortLink(CreateShortUrlRequest request) throws ApiException {
        return shortenerClient.shortenUrl(request.getUrl().toString());
    }

    public Object getShortLink(String code) throws ApiException {
        return shortenerClient.getShortLink(code);
    }


}
