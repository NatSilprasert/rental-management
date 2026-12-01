import * as React from "react"
import { cn } from "cn"

import { FIELD } from "@/components/ui/styles"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(FIELD, "field-sizing-content min-h-24 w-full min-w-0 px-2.5 py-2 sm:px-3", className)}
      {...props}
    />
  )
}

export { Textarea }
