import { markRaw } from 'vue'
import HttpUtils from '@/plugins/httputil'
import type { Document } from './schema'

// All open editors share one immutable document. A failed request can be retried.
let pending: Promise<Document> | undefined
export function loadSchema(): Promise<Document> {
  pending ??= HttpUtils.get('api/config/schema').then(result => {
    const doc = result.obj
    if (!result.success || !doc?.$defs?.Inbound || !doc?.properties?.dns) throw new Error('schema')
    return markRaw(doc) as Document
  }).catch(error => {
    pending = undefined
    throw error
  })
  return pending
}
