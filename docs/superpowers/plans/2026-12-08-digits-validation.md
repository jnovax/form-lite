# Digits Validation Implementation Plan

**Goal:** Support composable ASCII digit validation and convenient phone input.

**Architecture:** Validate rules on the server; expose field metadata to a shared embedded script for generated and hand-written controls. Sanitize paste before applying the configured maximum.

**Tech Stack:** Go 1.24, HTML templates, browser JavaScript.

**Spec:** Approved design in conversation, 2026-12-08.

## Tasks

- [ ] Add failing Go tests for digits, optional and required values, rule order, and rendered field metadata; implement validation and rendering.
- [ ] Add a failing JavaScript test for input and paste normalization, including selection and max length; implement shared script and include it in rendered pages.
- [ ] Update the example configuration and README; run Go tests, JavaScript tests, and go vet.
