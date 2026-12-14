# Playing with Friends

Status: Not started

## Description

This release is all about allowing people to play together.

## Out of Scope

- in-game config. Pass a server to connect to via command line arguments

## Decisions

- **Protocol extensibility:** Keep the client-server protocol open to spell slot/type, target/aim coordinates, and aiming/channeling state so future `v4` spells (such as the sniping skill-shot) don't require a protocol rewrite. Camera pan and crosshair preview remain client-side presentation.

## Tasks

- [ ] Add a server
- [ ] Add networking to the magewars client
- [ ] adopt or invent a client-server communication protocol
