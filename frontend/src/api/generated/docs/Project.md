
# Project


## Properties

Name | Type
------------ | -------------
`id` | string
`tagId` | string
`name` | string
`color` | string
`timeBudgetHours` | number
`tagIds` | Set&lt;string&gt;
`totalTimeMs` | number
`taskTimeMs` | number
`flexEnabled` | boolean
`flexDepositTagId` | string
`flexWithdrawalTagId` | string
`flexBalanceMs` | number
`archived` | boolean
`archivedAt` | Date

## Example

```typescript
import type { Project } from ''

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "tagId": null,
  "name": null,
  "color": null,
  "timeBudgetHours": null,
  "tagIds": null,
  "totalTimeMs": null,
  "taskTimeMs": null,
  "flexEnabled": null,
  "flexDepositTagId": null,
  "flexWithdrawalTagId": null,
  "flexBalanceMs": null,
  "archived": null,
  "archivedAt": null,
} satisfies Project

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as Project
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


