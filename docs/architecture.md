# Architecture

## Scope

A Go starter that allocates a requested load across declared generator capacities by ascending marginal cost. It is a planning example, not a live grid controller or demand forecasting model.

## Design

The starter keeps domain logic in a small library and exposes a deterministic command-line example. Inputs and validation are explicit; no external service or credential is required.

## Production considerations

Before adapting this prototype for production, define persistence, authentication, observability, operational limits, threat model, and integration tests for the target environment.
