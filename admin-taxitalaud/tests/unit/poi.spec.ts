import { describe, expect, it } from 'vitest'
import { uniqueIslands } from '~/utils/poi'

describe('uniqueIslands', () => {
  it('mengembalikan pulau unik yang terurut abjad', () => {
    const islands = uniqueIslands([
      { island: 'Salibabu' },
      { island: 'Karakelang' },
      { island: 'Salibabu' },
      { island: 'Miangas' }
    ])
    expect(islands).toEqual(['Karakelang', 'Miangas', 'Salibabu'])
  })

  it('membuang nilai kosong dan spasi berlebih', () => {
    const islands = uniqueIslands([
      { island: '  Nanusa  ' },
      { island: '' },
      { island: '   ' },
      { island: 'Kabaruan' }
    ])
    expect(islands).toEqual(['Kabaruan', 'Nanusa'])
  })

  it('mengembalikan daftar kosong untuk tanpa data', () => {
    expect(uniqueIslands([])).toEqual([])
  })
})
