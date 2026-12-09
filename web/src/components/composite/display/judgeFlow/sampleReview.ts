import { DROPPED_FINDING_SUMMARY } from './sampleRun'
import type { CheckerReview, ReviewFile } from '@api/apiTypes'

// The errors checker of the sample run, as GET /api/judge/runs/{id}/checkers/0
// returns it.

export const IGNORED_ERROR_RULE = 'Never ignore a returned error: assign it and handle it.'
export const WRAP_ERROR_RULE =
  'Wrap every returned error with context: fmt.Errorf("doing X: %w", err).'
export const READ_ERROR_WHY =
  'The error from os.ReadFile is assigned to `_` and dropped, so a missing file quietly gives an empty Config.'

const config: ReviewFile = {
  path: 'config.go',
  change: 'added',
  status: 'fail',
  findings: 3,
  dropped: 0,
  rules: [IGNORED_ERROR_RULE, WRAP_ERROR_RULE],
  comments: [
    {
      line: 40,
      severity: 'block',
      blocks: true,
      rule: WRAP_ERROR_RULE,
      why: 'LoadConfig has no error return, so the read and parse errors cannot reach the caller.',
      evidence: '`func LoadConfig(path string) Config` has no error result.',
    },
  ],
  hunks: [
    {
      header: '@@ -0,0 +1,15 @@',
      lines: [
        { kind: 'added', new: 1, text: 'package main' },
        { kind: 'added', new: 2, text: '' },
        { kind: 'added', new: 3, text: 'import (' },
        { kind: 'added', new: 4, text: '\t"encoding/json"' },
        { kind: 'added', new: 5, text: '\t"os"' },
        { kind: 'added', new: 6, text: ')' },
        { kind: 'added', new: 7, text: '' },
        { kind: 'added', new: 8, text: 'type Config struct{ Name string }' },
        { kind: 'added', new: 9, text: '' },
        { kind: 'added', new: 10, text: 'func LoadConfig(path string) Config {' },
        {
          kind: 'added',
          new: 11,
          text: '\tdata, _ := os.ReadFile(path)',
          comments: [
            {
              line: 11,
              severity: 'block',
              blocks: true,
              rule: IGNORED_ERROR_RULE,
              why: READ_ERROR_WHY,
              evidence:
                '`data, _ := os.ReadFile(path)`: LoadConfig("missing.json") returns Config{}.',
            },
          ],
        },
        { kind: 'added', new: 12, text: '\tvar c Config' },
        {
          kind: 'added',
          new: 13,
          text: '\tjson.Unmarshal(data, &c)',
          comments: [
            {
              line: 13,
              severity: 'block',
              blocks: true,
              rule: IGNORED_ERROR_RULE,
              why: 'The error from json.Unmarshal is never assigned, so malformed JSON is accepted.',
            },
          ],
        },
        { kind: 'added', new: 14, text: '\treturn c' },
        { kind: 'added', new: 15, text: '}' },
      ],
    },
  ],
}

const loader: ReviewFile = {
  path: 'internal/loader/loader.go',
  change: 'modified',
  status: 'pass',
  findings: 0,
  dropped: 1,
  rules: [],
  comments: [],
  hunks: [
    {
      header: '@@ -8,4 +8,5 @@ func Load(dir string) ([]byte, error) {',
      lines: [
        { kind: 'context', old: 8, new: 8, text: '\tdata, err := os.ReadFile(path)' },
        { kind: 'context', old: 9, new: 9, text: '\tif err != nil {' },
        { kind: 'removed', old: 10, text: '\t\treturn nil, err' },
        {
          kind: 'added',
          new: 10,
          text: '\t\treturn nil, fmt.Errorf("reading %s: %w", path, err)',
        },
        { kind: 'context', old: 11, new: 11, text: '\t}' },
        {
          kind: 'added',
          new: 12,
          text: '\treturn data, nil',
          comments: [
            {
              line: 12,
              severity: 'warn',
              blocks: false,
              rule: DROPPED_FINDING_SUMMARY,
              dropped: true,
            },
          ],
        },
      ],
    },
  ],
}

export const SAMPLE_REVIEW: CheckerReview = {
  index: 0,
  skill: 'errors-wrapped',
  aspect: 'errors-wrapped',
  rule: `${IGNORED_ERROR_RULE}\n${WRAP_ERROR_RULE}`,
  diffKept: true,
  files: [config, loader],
}

// The same checker in a run recorded before the judge kept its patches.
export const NO_DIFF_REVIEW: CheckerReview = {
  ...SAMPLE_REVIEW,
  diffKept: false,
  files: SAMPLE_REVIEW.files.map((file) => ({
    ...file,
    change: undefined,
    hunks: [],
    comments: [
      ...file.hunks.flatMap((hunk) => hunk.lines.flatMap((line) => line.comments ?? [])),
      ...file.comments,
    ],
  })),
}

export const PASSED_REVIEW: CheckerReview = {
  ...SAMPLE_REVIEW,
  files: [loader],
}
