OAPI_CODEGEN = go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen@v1.3.6

.PHONY: openapi
openapi: openapi_http openapi_js

.PHONY: openapi_http
openapi_http:
	$(OAPI_CODEGEN) -generate types -o internal/trainings/openapi_types.gen.go -package main api/openapi/trainings.yml
	$(OAPI_CODEGEN) -generate chi-server -o internal/trainings/openapi_api.gen.go -package main api/openapi/trainings.yml

	$(OAPI_CODEGEN) -generate types -o internal/trainer/openapi_types.gen.go -package main api/openapi/trainer.yml
	$(OAPI_CODEGEN) -generate chi-server -o internal/trainer/openapi_api.gen.go -package main api/openapi/trainer.yml

	$(OAPI_CODEGEN) -generate types -o internal/users/openapi_types.gen.go -package main api/openapi/users.yml
	$(OAPI_CODEGEN) -generate chi-server -o internal/users/openapi_api.gen.go -package main api/openapi/users.yml

.PHONY: openapi_js
openapi_js:
	docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli:v4.3.0 generate \
        -i /local/api/openapi/trainings.yml \
        -g javascript \
        -o /local/web/src/repositories/clients/trainings

	docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli:v4.3.0 generate \
		-i /local/api/openapi/trainer.yml \
		-g javascript \
		-o /local/web/src/repositories/clients/trainer

	docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli:v4.3.0 generate \
		-i /local/api/openapi/users.yml \
		-g javascript \
		-o /local/web/src/repositories/clients/users

.PHONY: proto
proto:
	protoc --go_out=plugins=grpc:internal/common/genproto/trainer -I api/protobuf api/protobuf/trainer.proto
	protoc --go_out=plugins=grpc:internal/common/genproto/users -I api/protobuf api/protobuf/users.proto

.PHONY: sqlc
sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

.PHONY: lint
lint:
	@./scripts/lint.sh trainer
	@./scripts/lint.sh trainings
	@./scripts/lint.sh users
