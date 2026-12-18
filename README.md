# Supervisor

Purpose of the Supervisor is to run the Minecraft server as a child process in order to fulfill the following:
- Manage Minecraft server lifecycle
- Find out what credentials are configured for Minecraft server management protocol or configure them
- Configuring velocity/bungee secret
- Provide metadata server via `metadata.chunks.internal`
- Provide SCP server for filesystem access

# Development

For development the following prerequisites are needed
- Docker
- Make

Test the Supervisor by running `make dev-<java-version>` e.g. `make dev-java-25`. You can specify `MC_VERSION` and `PAPER_BUILD`
to test a specific paper release. For example `make dev-java-25 MC_VERSION=1.8.8 PAPER_BUILD=445`.