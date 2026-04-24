(function () {
  const BUTTON_ID = 'asset-library-local-upload'
  const INPUT_ID = 'asset-library-local-upload-input'
  const MAX_UPLOAD_IMAGE_BYTES = 1200 * 1024
  const MAX_UPLOAD_IMAGE_DIMENSION = 1280

  function isAssetLibraryPage() {
    return location.pathname === '/asset-library' || location.pathname === '/character-library'
  }

  function getToken() {
    return localStorage.getItem('token') || ''
  }

  async function parseResponse(response) {
    const body = await response.json().catch(() => ({}))
    if (!response.ok || body.success === false) {
      throw new Error(body.error?.message || body.message || '请求失败')
    }
    return body.data
  }

  async function compressImageForUpload(file) {
    if (!file.type.startsWith('image/') || file.size <= MAX_UPLOAD_IMAGE_BYTES) {
      return file
    }

    try {
      const bitmap = await createImageBitmap(file)
      const scale = Math.min(1, MAX_UPLOAD_IMAGE_DIMENSION / Math.max(bitmap.width, bitmap.height))
      const canvas = document.createElement('canvas')
      canvas.width = Math.max(1, Math.round(bitmap.width * scale))
      canvas.height = Math.max(1, Math.round(bitmap.height * scale))

      const context = canvas.getContext('2d')
      if (!context) {
        return file
      }

      context.fillStyle = '#fff'
      context.fillRect(0, 0, canvas.width, canvas.height)
      context.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
      bitmap.close?.()

      const blob = await new Promise((resolve) => {
        canvas.toBlob(resolve, 'image/jpeg', 0.82)
      })

      if (!blob || blob.size >= file.size) {
        return file
      }

      const name = file.name.replace(/\.[^.]+$/, '') || 'image'
      return new File([blob], `${name}.jpg`, {
        type: 'image/jpeg',
        lastModified: Date.now()
      })
    } catch (error) {
      console.warn('Image compression skipped before asset upload:', error)
      return file
    }
  }

  async function uploadAndCreateAsset(file) {
    const token = getToken()
    if (!token) {
      throw new Error('请先登录后再上传')
    }

    const uploadFile = await compressImageForUpload(file)
    const form = new FormData()
    form.append('file', uploadFile)

    const uploaded = await fetch('/api/v1/upload/image', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`
      },
      body: form
    }).then(parseResponse)

    await fetch('/api/v1/assets', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        name: uploadFile.name || uploaded.filename,
        type: 'image',
        category: 'uploaded',
        url: uploaded.url,
        local_path: uploaded.local_path,
        file_size: uploaded.size,
        mime_type: uploadFile.type || file.type
      })
    }).then(parseResponse)
  }

  function toast(message, isError) {
    const el = document.createElement('div')
    el.textContent = message
    el.style.cssText = [
      'position:fixed',
      'top:76px',
      'left:50%',
      'transform:translateX(-50%)',
      'z-index:99999',
      'padding:10px 16px',
      'border-radius:8px',
      'font-size:14px',
      'color:#fff',
      'box-shadow:0 10px 24px rgba(15,23,42,.16)',
      `background:${isError ? '#ef4444' : '#0ea5e9'}`
    ].join(';')
    document.body.appendChild(el)
    setTimeout(() => el.remove(), 2200)
  }

  function ensureUploadButton() {
    if (!isAssetLibraryPage()) return
    if (document.getElementById(BUTTON_ID)) return

    const searchArea = document.querySelector('.asset-search')
    if (!searchArea) return

    const input = document.createElement('input')
    input.id = INPUT_ID
    input.type = 'file'
    input.accept = 'image/png,image/jpeg,image/webp,image/gif'
    input.style.display = 'none'

    const button = document.createElement('button')
    button.id = BUTTON_ID
    button.type = 'button'
    button.textContent = '上传图片'
    button.style.cssText = [
      'height:32px',
      'min-width:96px',
      'margin-right:12px',
      'padding:0 16px',
      'border:1px solid #0ea5e9',
      'border-radius:8px',
      'background:#0ea5e9',
      'color:#fff',
      'font-size:14px',
      'font-weight:600',
      'cursor:pointer',
      'white-space:nowrap'
    ].join(';')

    button.addEventListener('click', () => input.click())
    input.addEventListener('change', async () => {
      const file = input.files && input.files[0]
      if (!file) return
      if (!file.type.startsWith('image/')) {
        toast('只能上传图片文件', true)
        input.value = ''
        return
      }

      button.disabled = true
      button.textContent = '上传中...'
      button.style.opacity = '0.72'
      try {
        await uploadAndCreateAsset(file)
        toast('图片已上传到素材库', false)
        setTimeout(() => location.reload(), 500)
      } catch (error) {
        toast(error?.message || '上传图片失败', true)
      } finally {
        button.disabled = false
        button.textContent = '上传图片'
        button.style.opacity = '1'
        input.value = ''
      }
    })

    searchArea.prepend(input)
    searchArea.prepend(button)
  }

  function schedule() {
    requestAnimationFrame(ensureUploadButton)
    setTimeout(ensureUploadButton, 300)
    setTimeout(ensureUploadButton, 1000)
  }

  document.addEventListener('DOMContentLoaded', schedule)
  window.addEventListener('popstate', schedule)
  document.addEventListener('click', () => setTimeout(schedule, 50), true)
  new MutationObserver(schedule).observe(document.documentElement, { childList: true, subtree: true })
  schedule()
})()
