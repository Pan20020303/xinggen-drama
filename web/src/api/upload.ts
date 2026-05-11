import request from '../utils/request'

const MAX_UPLOAD_IMAGE_BYTES = 1200 * 1024
const MAX_UPLOAD_IMAGE_DIMENSION = 1280

async function compressImageForUpload(file: File): Promise<File> {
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

    const blob = await new Promise<Blob | null>((resolve) => {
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
    console.warn('Image compression skipped before upload:', error)
    return file
  }
}

export const uploadAPI = {
  async uploadImage(file: File) {
    const uploadFile = await compressImageForUpload(file)
    const formData = new FormData()
    formData.append('file', uploadFile)
    return request.post<{
      url: string
      local_path?: string
      filename: string
      size: number
    }>('/upload/image', formData)
  },
  uploadVideo(file: File) {
    const formData = new FormData()
    formData.append('file', file)
    return request.post<{
      url: string
      local_path?: string
      filename: string
      size: number
    }>('/upload/video', formData)
  },
  uploadAudio(file: File) {
    const formData = new FormData()
    formData.append('file', file)
    return request.post<{
      url: string
      local_path?: string
      filename: string
      size: number
    }>('/upload/audio', formData)
  },
  uploadFile(file: File) {
    return this.uploadImage(file)
  }
}
