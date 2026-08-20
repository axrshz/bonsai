# Bonsai

A minimal dynamo style distributed key-value store written in Go.

## Overview

Bonsai is an in-memory key-value store that simulates a 5-node cluster in a single process. Keys are distributed across nodes using a consistent-hash ring, and each key is replicated to `replicationFactor` (3) nodes. Reads and writes tolerate node failures through quorum:

- `replicationFactor = 3`
- `writeQuorum = 2`
- `readQuorum = 2`

## Components

- `main.go` — HTTP API (`/set`, `/get`, `/delete`) over a `Store` interface.
- `store.go` — `Node`: a single thread-safe (RWMutex) in-memory key-value node.
- `hash.go` — `Ring`: consistent-hash ring using FNV-32a; maps each key to its owning nodes.
- `cluster.go` — `Cluster`: combines nodes into a ring and applies quorum logic.

## Run

```
go run .
```

The server listens on `http://localhost:8080`.

## API

Set a key:

```
curl -X POST localhost:8080/set -d '{"key":"name","value":"bonsai"}'
```

Get a key:

```
curl "localhost:8080/get?key=name"
```

Delete a key:

```
curl "localhost:8080/delete?key=name"
```
