import { StateMessageView } from './StateMessageView'

export default {
  Loading: <StateMessageView kind="loading" message="Loading skills..." />,
  Empty: <StateMessageView kind="empty" message="No events yet. Hook activity will appear here." />,
  Error: <StateMessageView kind="error" message="reading events: permission denied" />,
}
