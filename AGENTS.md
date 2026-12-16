## Overview
dcash is a distributed key value store. It uses TCP based protocol for server to client, gRPC for peer to peer communication.

## Project Layout
- `cmd/dcash` - Entrypoint for dcash node
- `internal/cache` - Implements sharded map used by the node to save key values.
- `internal/consistenthash` - Implements consistent hashing for adding, removing, finding distributed nodes
- `internal/node` - Implements the client facing custom TCP protocol.
- `internal/shard` - Concurrent safe go map with TTL key support.
- `Dockerfile` - Builds the node
- `docker-compose.yml` - Spins up two nodes (node1, node2) using Dockerfile, and a linux machine (client) with `nc` installed which can be used for testing the nodes.

## Networking & Ports
- Client to server: TCP on port 6368
- Peer to peer: gRPC on port 6369

## Commands
- `docker compose up --build -d` - Starts the two nodes, and a linux server, useful for testing.
- `docker compose exec client sh` - To sh into the client (linux machine) which has nc installed.
- `docker compose exec -T client sh -c 'printf "<COMMAND>\n" | nc -w 1 <NODE> 6368'` - Sends a TCP command to the node. Replace `node` with the target IP and `COMMAND` with the command to be tested. 
- `docker compose down` - Stops the docker container, run for clearing resource.
- `go test -race -v ./...` - Runs go tests in the entire project.
- `git switch -c <feature-branch-name>` - Create a feature branch for working on a particular task

## Conventions
- `SET <key> <value>` - SET command stores the key value in a node. Enclose `<value>` in double quotes in case of space seperated value. Receives `OK\n` on sucess.
- `SET <key> <value> EX <second>` - SET command with TTL
- `GET <key>` - GET command retrieves value of key.
- `DEL <key>` - DEL command Delete a stored key.
- `EXISTS <key>` - EXISTS command checks if key existed in store.

## PR Expectations
- Before starting a task, create and switch to a dedicated branch from the current default branch unless the task specifies.
- Work in small, reviewable increments touching only the required files for the current task.
- Propose a plan, and list files before making edits.
- Add or update tests alongside changes where possible and run the test.