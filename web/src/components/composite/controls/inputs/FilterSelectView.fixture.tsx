import { useState } from 'react'
import { ALL_FILTER_VALUE } from './consts'
import { FilterSelectView } from './FilterSelectView'

const Demo = () => {
  const [value, setValue] = useState(ALL_FILTER_VALUE)
  return (
    <FilterSelectView
      id="agent"
      label="Agent"
      value={value}
      options={['claude', 'cursor']}
      onChange={setValue}
    />
  )
}

export default { Default: <Demo /> }
