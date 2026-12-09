import { Button } from './Button'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from './Sheet'
import { Text } from './Text'

export default {
  Open: (
    <Sheet open>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>errors-wrapped</SheetTitle>
          <SheetDescription>sonnet checker · 2 files</SheetDescription>
        </SheetHeader>
        <div className="flex flex-col gap-3 p-4">
          <Text variant="bodySmall">The drawer body scrolls under its header.</Text>
          <Button variant="outline" className="w-fit">
            An action
          </Button>
        </div>
      </SheetContent>
    </Sheet>
  ),
}
