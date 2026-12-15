## Overview
dcash is a distributed key value store. It uses REST api for server to client, gRPC for peer to peer communication.

## Project Layout
- `cmd/dcash` - Entrypoint for dcash node
- `internal/cache` - Implements sharded map used by the node to save key values.
- `internal/consistenthash` - Implements consistent hashing for adding, removing, finding distributed nodes
- `internal/node` - Implements the client facing REST server.
- `internal/shard` - Concurrent safe go map with TTL key support.
- `Dockerfile` - Builds the node
- `docker-compose.yml` - Spins up two nodes (node1, node2) using Dockerfile, and a linux machine with `curl` installed which can be used for testing the nodes.

## Commands
- `docker compose up --build -d` - Starts the two nodes, and a linux server, useful for testing.
- `docker compose down` - Stops the docker container, run for clearing resource.
- `go test -v ./...` - Runs go tests in the entire project.
- `git switch -c <feature-branch-name>` - Create a feature branch for working on a particular task

## PR Expectations
- Before starting a task, create and switch to a dedicated branch from the current branch (distributed-nodes).
- Work in small, reviewable increments touching only the required files required for the current task
- Propose a plan, and list files before making edits.
- Add or update tests alongside changes where possible and run the test.