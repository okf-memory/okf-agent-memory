---
type: Decision
title: Unicode and Deterministic Search
description: "Search tokenizes Unicode letters and digits, splits CJK runs into bigrams, enforces symmetrical tokenized DF/TF with exact matching for short stems, and caps metadata frequencies."
tags: [search, unicode, determinism, bm25]
generated: { by: agent/claude-code, at: "2026-12-23T06:29:39Z" }
---

# Unicode and Deterministic Search

Token boundaries use Unicode character classes. Equal rounded scores are ordered by concept ID. See [Go Single-Binary CLI and MCP Architecture Decision](tooling-decision.md).

## BM25 Scoring Symmetry & Field Normalization

Document Frequency (DF) and Term Frequency (TF) share unified tokenization and matching rules:
* Short query tokens (< 4 runes) require exact token matches to prevent DF/TF collapse on common acronyms (e.g. `ci`, `ui`, `id`) and prefix false positives on short stems (e.g. `log` vs. `login`).
* Tokens with length >= 4 runes support prefix matching.
* Metadata fields enforce bounded TF saturation caps (Title: 2.0, Tags: 2.0, Description: 3.0, ID: 2.0, Body: 5.0) to prevent keyword stuffing.

## CJK Segmentation

Chinese and Japanese are written without spaces, so splitting on punctuation alone indexes whole phrases as one token and makes ordinary two- or three-character words unfindable. Runs of Han, Hiragana, and Katakana are therefore split into overlapping bigrams:
* Documents index bigrams plus single characters. Queries use bigrams only, unless the run is a single character, so sharing one character is not a match.
* Words are split at script boundaries, so `OKF知識` matches both `okf` and `知識`.
* Hangul is unchanged because Korean separates words with spaces.
* Query terms stay OR-combined, so a long query can still match a concept that shares only one bigram with it.

Rejected alternative: dictionary-based segmentation is more precise, but needs a third-party package or an embedded dictionary, which conflicts with the zero-dependency rule.
