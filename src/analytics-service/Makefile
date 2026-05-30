SHORTENER_CLIENT_DIR := ../../packages/python/shortener-client

get-shortener:
	npx --yes @openapitools/openapi-generator-cli@2.13.5 generate -i ../../contracts/openapi/shortener.yaml -g python -o $(SHORTENER_CLIENT_DIR) --additional-properties "packageName=shortener_client,projectName=shortener-client,licenseInfo=MIT"

install-shortener: get-shortener
	python -m pip install $(SHORTENER_CLIENT_DIR)
