FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /cabinet ./cmd/cabinet

FROM scratch
COPY --from=build /cabinet /cabinet
USER 65532:65532
ENV CABINET_ADDR=:5211
EXPOSE 5211
ENTRYPOINT ["/cabinet"]
