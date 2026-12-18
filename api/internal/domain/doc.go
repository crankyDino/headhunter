// Package domain is the innermost layer: entities, value objects, and
// repository/service interfaces. It must not import anything from
// application, infrastructure, or interfaces — see ADR-0001. Enforced by
// depguard in .golangci.yml, not by convention alone.
//
// Empty for now; the first real domain types (User, CV, Listing,
// SearchProfile, ...) land with Slice 1 (schema/RLS) and Slice 3
// (CV model).
package domain
