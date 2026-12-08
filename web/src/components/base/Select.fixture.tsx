import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from './Select'

export default {
  Default: (
    <Select>
      <SelectTrigger className="w-48">
        <SelectValue placeholder="Select a fruit" />
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          <SelectLabel>Fruits</SelectLabel>
          <SelectItem value="apple">Apple</SelectItem>
          <SelectItem value="banana">Banana</SelectItem>
          <SelectItem value="orange">Orange</SelectItem>
          <SelectItem value="pear" disabled>
            Pear
          </SelectItem>
        </SelectGroup>
      </SelectContent>
    </Select>
  ),
  GroupedFields: (
    <Select defaultValue="branch">
      <SelectTrigger className="w-56">
        <SelectValue placeholder="Select a field" />
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          <SelectLabel>Endpoint fields</SelectLabel>
          <SelectItem value="command">Command</SelectItem>
          <SelectItem value="file">File</SelectItem>
        </SelectGroup>
        <SelectSeparator />
        <SelectGroup>
          <SelectLabel>Detection fields</SelectLabel>
          <SelectItem value="severity">Severity</SelectItem>
        </SelectGroup>
        <SelectSeparator />
        <SelectGroup>
          <SelectLabel>Shared fields</SelectLabel>
          <SelectItem value="repository">Repository</SelectItem>
          <SelectItem value="branch">Branch</SelectItem>
        </SelectGroup>
      </SelectContent>
    </Select>
  ),
}
