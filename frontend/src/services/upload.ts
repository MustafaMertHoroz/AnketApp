import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080/api/v1';

export const STORAGE_BUCKETS = {
  AVATARS: 'avatars',
  POSTS: 'posts',
  POLLS: 'polls'
};

export const uploadImage = async (
  file: File,
  bucket: string,
  path?: string
): Promise<string | null> => {
  try {
    const formData = new FormData();
    
    // Backend expects 'image' for posts/polls and 'avatar' for avatars
    const fieldName = bucket === STORAGE_BUCKETS.AVATARS ? 'avatar' : 'image';
    formData.append(fieldName, file);

    let endpoint = '';
    switch (bucket) {
      case STORAGE_BUCKETS.POSTS:
        endpoint = '/posts/upload-image';
        break;
      case STORAGE_BUCKETS.POLLS:
        endpoint = '/polls/upload-image';
        break;
      case STORAGE_BUCKETS.AVATARS:
        endpoint = '/users/avatar';
        break;
      default:
        console.error('Unknown bucket:', bucket);
        return null;
    }

    // Get username from localStorage for authentication
    const username = localStorage.getItem('username');
    const headers: any = {
      'Content-Type': 'multipart/form-data',
    };
    
    if (username) {
      headers['X-Username'] = username;
    }

    const response = await axios.post(`${API_BASE_URL}${endpoint}`, formData, {
      headers,
    });

    // Backend returns different response formats
    if (response.data) {
      return response.data.image_url || response.data.avatar_url || response.data.url;
    }

    return null;
  } catch (error) {
    console.error('Upload error:', error);
    return null;
  }
};

export const deleteImage = async (
  bucket: string,
  path: string
): Promise<boolean> => {
  // Backend doesn't have delete endpoints for images yet
  // This is a placeholder for future implementation
  console.warn('Delete image not implemented yet');
  return true;
};