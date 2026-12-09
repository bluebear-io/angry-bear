import { SpeechBubbleView } from './SpeechBubbleView'

export default {
  Talk: (
    <SpeechBubbleView
      owner="go-tests"
      bubble={{ text: 'config_test.go covers the missing-file case.', tone: 'neutral', seq: 1 }}
    />
  ),
  Block: (
    <SpeechBubbleView
      owner="errors-wrapped"
      bubble={{ text: 'config.go:11 os.ReadFile error discarded with `_`', tone: 'block', seq: 2 }}
    />
  ),
  Warn: (
    <SpeechBubbleView
      owner="docs-standards"
      bubble={{
        text: 'docs/config.md:4 the doc still says LoadConfig never fails',
        tone: 'warn',
        seq: 3,
      }}
    />
  ),
  Pass: (
    <SpeechBubbleView owner="go-tests" bubble={{ text: 'Looks right.', tone: 'pass', seq: 4 }} />
  ),
}
