# Graph Database

Dagoba is an in-memory graph database designed to map complex networks of data (like social connections, infrastructure dependencies, or recommendation paths) and query them instantly using a connected pipeline engine.

## Core Capability

The main advantage of this engine is lazy evaluation using streaming channels. 

When you chain long queries together—such as looking up a user's friends, then their friends' managers, and filtering by specific jobs—the database does not look up the entire network at once. Instead, it spins up independent worker routines for each step of your query, connected like a pipeline. 

Data flows through these steps concurrently. If you only ask for the first matching result, the engine stops calculating the moment that single result is found. This prevents wasting CPU cycles on massive datasets.

## Project Structure

* cmd/dagoba/main.go: Entry point to start the database engine.
* internal/graph/graph.go: Manages the core data memory layouts and fast lookup maps.
* internal/query/pipeline.go: Manages the state tracking tokens as they move through the graph.
* internal/query/query.go: Provides the clean, chainable coding language to run lookups like Out, In, and Filter.

## Automation Scripts

* build.bat: Compiles the source files into a single executable binary in the bin directory.
* test.bat: Runs all unit and integration tests to verify internal storage logic and query correctness.
