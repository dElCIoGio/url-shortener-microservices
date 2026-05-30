package com.github.delciogio.apigateway.infrastructure;

import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.ApiClient;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.ApiException;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.api.DefaultApi;
import com.github.delciogio.apigateway.infrastructure.generated.shortener_client.model.CreateShortUrlRequest;
import org.springframework.stereotype.Service;

import java.net.URI;

@Service
public class URLShortenerClient {

    private final DefaultApi urlShortenerApi;

    public URLShortenerClient() {
        ApiClient client = new ApiClient();
        client.setBasePath("http://localhost:8001");
        this.urlShortenerApi = new DefaultApi(client);
    }

    private CreateShortUrlRequest createShortUrlRequest(String shortUrl) {
        CreateShortUrlRequest request = new CreateShortUrlRequest();
        request.setUrl(URI.create(shortUrl));
        return request;
    }

    public String shortenUrl(String url) throws ApiException {
        CreateShortUrlRequest request = createShortUrlRequest(url);
        return this.urlShortenerApi.createShortUrl(request);
    }

    public Object getShortLink(String code) throws ApiException {
        return this.urlShortenerApi.getShortUrl(code);
    }


}
