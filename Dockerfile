FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/kyrgyz-mcp ./cmd/kyrgyz-mcp \
    && mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/kyrgyz-mcp /kyrgyz-mcp
COPY --from=build --chown=nonroot:nonroot /out/data /data
COPY LICENSE NOTICE THIRD_PARTY_LICENSES /
# The data packages have their own licenses and are not part of the image:
# docker run --rm -v kyrgyz-data:/data IMAGE data install
ENV KYRGYZ_MCP_DATA=/data
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/kyrgyz-mcp"]
CMD ["stdio"]
