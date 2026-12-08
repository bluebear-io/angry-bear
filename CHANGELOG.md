# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial project scaffolding
- Commit judge (`angry-bear judge enable|disable|status|plan`): reviews each
  `git push` by an AI agent against the skills that cover its files, with lean
  checker sessions and a parent judge through the `claude` CLI; budget and
  waste guard, one reviewer per skill (no cost cap by default), evidence-only blocks, follow-up rounds on the fix's delta,
  verdict cache, background run, and the `Port-of` shortcut. Off by default;
  configured under `judge` in `config.json`.
