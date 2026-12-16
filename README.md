# dcash
Distributed cache cluster

## Starting nodes

Start a standalone node without any options:

```sh
./dcash
```

To initialize a node as part of a static cluster, pass every node address as a
comma-separated `--cluster` value. The first address must be the current node:

```sh
./dcash --cluster 192.168.50.10,192.168.50.11
```

This initializes the consistent hash ring with each listed address. Cluster
membership is static at startup. Client commands are routed to the owning node
using the key's hash; nodes communicate over gRPC on port `6369`.
