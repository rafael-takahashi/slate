import { marked } from 'marked'
import DOMPurify from 'dompurify'

marked.setOptions({ gfm: true, breaks: false })

DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  // data: is allowed in ALLOWED_URI_REGEXP only for inline images; strip it
  // from anything navigable so links can't smuggle data: documents.
  if (/^data:/i.test(node.getAttribute('href') ?? '')) {
    node.removeAttribute('href')
  }
  if (node.tagName === 'A') {
    node.setAttribute('rel', 'noopener noreferrer')
    node.setAttribute('target', '_blank')
  }
})

export function renderMarkdown(src: string): string {
  const html = marked.parse(src, { async: false }) as string
  return DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    ALLOWED_URI_REGEXP: /^(?:(?:https?|mailto|tel):|#|\/|data:image\/)/i,
    FORBID_TAGS: ['script', 'iframe', 'object', 'embed', 'style'],
    FORBID_ATTR: ['style', 'onerror', 'onload'],
  })
}
