# More Options for Killing Your Friends

Status: Not started

## Description

The goal for this release is to have more than just a fireball attack to shoot at other mages. Let's get some colourful Ice, Fire, Lightning etc attacks going, with AoE, different ranges, different reload speeds etc.

## Out of Scope

- Mage customisation, let's give everyone the same set of four spells

## Tasks

- Extending the systems that control motion with some more nuance
  - [ ] GroundFrictionSystem
    - Component: GroundFriction
    - gets everything with a GroundFriction component and assigns distinct Traction and Drag values based on what terrain they're on
  - [ ] FrictionSystem
    - Handles GroundFriction for non-player controlled objects on the ground
    - Other system(s) MAY Apply Acceleration for wind resistance, gravity, propulsion of various sorts (magic missile)?
  - [ ] AirDragSystem
    - Component: AirDrag
    - Handles drag effects for airborne objects
- New Spells
  - [ ] AoE theme
  - [ ] short range theme
  - [ ] long range/sniper theme
    - Aiming phase (2–4s window) before firing: camera pans far ahead in the facing direction (mage off-screen), `MovementIntent` steers a crosshair instead of moving the mage, and confirming fires the skill-shot at the targeted spot
  - [ ] Ice/slowing theme
