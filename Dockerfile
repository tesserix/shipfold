FROM golang:1.26-bookworm AS build
WORKDIR /src
ARG APP=notes
COPY go.* ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /notes ./cmd/${APP}

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /notes /notes
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/notes"]
