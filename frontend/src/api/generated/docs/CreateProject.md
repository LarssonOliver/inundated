
# CreateProject


## Properties

Name | Type
------------ | -------------
`name` | string
`color` | string
`timeBudgetHours` | number
`tagIds` | Set&lt;string&gt;
`flexEnabled` | boolean

## Example

```typescript
import type { CreateProject } from ''

// TODO: Update the object below with actual values
const example = {
  "name": null,
  "color": null,
  "timeBudgetHours": null,
  "tagIds": null,
  "flexEnabled": null,
} satisfies CreateProject

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateProject
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


