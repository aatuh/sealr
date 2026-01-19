// Package sealr provides the reusable GitVault core.
//
// The core is organized around a hexagonal architecture:
//   - domain: value types and parsing
//   - ports: interfaces for side effects
//   - services: application logic
//   - infra: default adapters for OS, git, and SOPS
//
// Use NewDefaultSystem for the built-in adapters or NewSystem with custom ports.
package sealr
