import { describe, expect, it, vi } from 'vitest'
import {
  VIDEO_PROMPT_TEMPLATES,
  VIDEO_TOOL_MODELS,
  createReferenceSlots,
  createVideoPromptChips,
  getVideoToolModelConfig,
  fillVideoPromptFromTemplate,
  pickRandomVideoPromptTemplate,
  buildVideoReferencePayload,
  inferVideoToolModelConfig,
  resolveAllowedVideoMode
} from '../toolTextToVideo.helpers'

describe('video prompt templates', () => {
  it('exposes preset templates for quick selection', () => {
    expect(VIDEO_PROMPT_TEMPLATES.length).toBeGreaterThanOrEqual(4)
    expect(VIDEO_PROMPT_TEMPLATES.map((item) => item.label)).toContain('城市漫游')
  })

  it('creates prompt chips from templates', () => {
    const chips = createVideoPromptChips(VIDEO_PROMPT_TEMPLATES)

    expect(chips.length).toBe(VIDEO_PROMPT_TEMPLATES.length)
    expect(chips[0]).toMatchObject({
      key: VIDEO_PROMPT_TEMPLATES[0].key,
      label: VIDEO_PROMPT_TEMPLATES[0].label
    })
  })

  it('fills the prompt directly from a selected template', () => {
    expect(fillVideoPromptFromTemplate(VIDEO_PROMPT_TEMPLATES[0])).toBe(VIDEO_PROMPT_TEMPLATES[0].prompt)
  })

  it('uses the dice helper to return one of the preset templates', () => {
    const randomSpy = vi.spyOn(Math, 'random').mockReturnValue(0.76)

    const picked = pickRandomVideoPromptTemplate(VIDEO_PROMPT_TEMPLATES)

    expect(VIDEO_PROMPT_TEMPLATES).toContainEqual(picked)
    randomSpy.mockRestore()
  })

  it('builds a no-reference payload in text mode', () => {
    expect(buildVideoReferencePayload('text', [], 0)).toEqual({
      reference_mode: 'none'
    })
  })

  it('prefers local path when building image-reference payload', () => {
    expect(
      buildVideoReferencePayload('image', [{
        url: '/static/images/example.png',
        localPath: 'images/example.png'
      }], 2)
    ).toEqual({
      reference_mode: 'single',
      image_url: '/static/images/example.png',
      image_local_path: 'images/example.png'
    })
  })

  it('builds a multiple-reference payload when model allows more than one reference image', () => {
    expect(
      buildVideoReferencePayload('image', [
        { url: '/static/images/a.png', localPath: 'images/a.png' },
        { url: 'https://example.com/b.png' }
      ], 2)
    ).toEqual({
      reference_mode: 'multiple',
      reference_image_urls: ['images/a.png', 'https://example.com/b.png']
    })
  })

  it('splits Wan R2V audio references into reference voice urls', () => {
    expect(
      buildVideoReferencePayload('image', [
        { url: '/static/images/a.png', localPath: 'images/a.png', mediaType: 'image' },
        { url: '/static/audios/voice.mp3', localPath: 'audios/voice.mp3', mediaType: 'audio' }
      ], 5)
    ).toEqual({
      reference_mode: 'multiple',
      reference_image_urls: ['images/a.png'],
      reference_voice_urls: ['audios/voice.mp3']
    })
  })

  it('returns a text-only model config fallback when model id is unknown', () => {
    expect(getVideoToolModelConfig('unknown-model').id).toBe(VIDEO_TOOL_MODELS[0].id)
  })

  it('limits Wan image-to-video to first and last frame references', () => {
    const model = inferVideoToolModelConfig('wan2.7-i2v', 'aliyun')

    expect(model.maxReferenceImages).toBe(2)
    expect(model.durationOptions[0]).toBe(1)
    expect(model.durationOptions.at(-1)).toBe(15)
  })

  it('keeps Wan reference-to-video multi-reference capacity', () => {
    const model = inferVideoToolModelConfig('wan2.7-r2v', 'aliyun')

    expect(model.maxReferenceImages).toBe(5)
    expect(model.aspectRatioOptions).toContain('4:3')
  })

  it('forces image mode back to text when selected model does not support image references', () => {
    const textOnlyModel = getVideoToolModelConfig('doubao-seedance-1-0-lite-t2v-250428')
    expect(resolveAllowedVideoMode('image', textOnlyModel)).toBe('text')
  })

  it('creates fixed-size reference slots from current references', () => {
    const slots = createReferenceSlots([
      { url: '/static/images/a.png' },
      null,
      { url: '/static/images/c.png' }
    ], 4)

    expect(slots).toHaveLength(4)
    expect(slots[0]).toEqual({ url: '/static/images/a.png' })
    expect(slots[1]).toBeNull()
    expect(slots[2]).toEqual({ url: '/static/images/c.png' })
    expect(slots[3]).toBeNull()
  })
})
