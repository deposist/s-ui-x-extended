import { describe, expect, it } from 'vitest'

import { parseMarkdownBlocks } from './markdown'

describe('parseMarkdownBlocks', () => {
  it('keeps headings, paragraphs, lists and code as structured blocks', () => {
    const blocks = parseMarkdownBlocks(`# Release Notes\n\nPlain **bold** and \`code\`.\n\n- first\n- second\n\n\`\`\`\nraw <b>html</b>\n\`\`\``)

    expect(blocks).toEqual([
      { type: 'heading', level: 1, inline: [{ type: 'text', text: 'Release Notes' }] },
      {
        type: 'paragraph',
        inline: [
          { type: 'text', text: 'Plain ' },
          { type: 'strong', text: 'bold' },
          { type: 'text', text: ' and ' },
          { type: 'code', text: 'code' },
          { type: 'text', text: '.' },
        ],
      },
      {
        type: 'list',
        ordered: false,
        items: [
          [{ type: 'text', text: 'first' }],
          [{ type: 'text', text: 'second' }],
        ],
      },
      { type: 'code', text: 'raw <b>html</b>' },
    ])
  })
})

describe('release note links', () => {
  it('keeps link labels, punctuation and code separate', () => {
    const href = 'https://github.com/deposist/s-ui-x-extended/issues/11'
    expect(parseMarkdownBlocks('See [#11](' + href + ') and `[example](' + href + ')`.')).toEqual([
      { type: 'paragraph', inline: [
        { type: 'text', text: 'See ' },
        { type: 'link', text: '#11', href },
        { type: 'text', text: ' and ' },
        { type: 'code', text: '[example](' + href + ')' },
        { type: 'text', text: '.' },
      ] },
    ])
  })

  it('leaves off-site destinations and image syntax as text', () => {
    for (const target of [
      'javascript:alert(1)', 'https://github.com.example.org/deposist/s-ui-x-extended/issues/1',
      'https://github.com/other/s-ui-x-extended/issues/1',
      'https://github.com/deposist/s-ui-x-extended/issues/../../../other',
      'https://github.com/deposist/s-ui-x-extended/blob/%2e%2e/elsewhere',
    ]) {
      const text = '[link](' + target + ')'
      expect(parseMarkdownBlocks(text)).toEqual([{ type: 'paragraph', inline: [{ type: 'text', text }] }])
    }
    const image = '![image](https://github.com/deposist/s-ui-x-extended/blob/main/image.png)'
    expect(parseMarkdownBlocks(image)).toEqual([{ type: 'paragraph', inline: [{ type: 'text', text: image }] }])
  })
})
