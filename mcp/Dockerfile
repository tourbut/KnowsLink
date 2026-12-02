# Build the remote MCP service as a static musl binary from the locked crate (SAR-MCP-RUST-001).
# The build image tag must match rust-toolchain.toml.
FROM rust:1.99.1-alpine@sha256:44819b27be4c97b0e4d7203bd2e02c4820f97700211b6a37fb4c246a2de59383 AS build
WORKDIR /src
COPY Cargo.toml Cargo.lock rust-toolchain.toml ./
# A placeholder main lets cargo resolve the manifest, so dependencies stay in their own cached layer.
RUN mkdir src && echo 'fn main() {}' >src/main.rs && cargo fetch --locked
COPY src ./src
COPY skills ./skills
RUN cargo build --release --locked

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /src/target/release/knowslink-mcp /knowslink-mcp
USER 65532:65532
EXPOSE 8090
ENTRYPOINT ["/knowslink-mcp"]
