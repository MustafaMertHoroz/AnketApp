import React, { useState, useRef } from 'react';
import { postService } from '../../services/api';
import { uploadImage, STORAGE_BUCKETS } from '../../services/upload';
import './CreatePost.css';

interface CreatePostProps {
  username?: string;
  currentUser?: string;
  communityId?: number;
  communityName?: string;
  onClose?: () => void;
  onPostCreated: (post?: any) => void;
}

const CreatePost: React.FC<CreatePostProps> = ({ username, currentUser, communityId, communityName, onClose, onPostCreated }) => {
  const user = username || currentUser || '';
  const [content, setContent] = useState('');
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleImageSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      if (file.size > 10 * 1024 * 1024) {
        setError('Resim boyutu 10MB\'dan küçük olmalıdır');
        return;
      }
      
      setImageFile(file);
      const reader = new FileReader();
      reader.onloadend = () => {
        setImagePreview(reader.result as string);
      };
      reader.readAsDataURL(file);
      setError('');
    }
  };

  const removeImage = () => {
    setImageFile(null);
    setImagePreview('');
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!content.trim() && !imageFile) return;

    setLoading(true);
    setError('');

    try {
      let imageUrl = '';
      
      // Önce resmi Supabase'e yükle
      if (imageFile) {
        const uploadedUrl = await uploadImage(
          imageFile,
          STORAGE_BUCKETS.POSTS,
          user
        );
        
        if (!uploadedUrl) {
          throw new Error('Resim yüklenemedi');
        }
        
        imageUrl = uploadedUrl;
      }
      
      // Sonra postu oluştur
      const newPost = await postService.createPost(content, user, imageUrl, communityId);
      
      // Formu temizle
      setContent('');
      removeImage();
      onPostCreated(newPost);
      if (onClose) onClose();
    } catch (err: any) {
      console.error('Post gönderme hatası:', err);
      setError(err.response?.data?.error || err.message || 'Post gönderilemedi');
    } finally {
      setLoading(false);
    }
  };

  return (
    <>
      {onClose && (
        <div className="create-post-modal">
          <div className="modal-overlay" onClick={onClose} />
          <div className="modal-content">
            <div className="modal-header">
              <h3>{communityName ? `${communityName} topluluğuna gönderi paylaş` : 'Yeni Gönderi'}</h3>
              <button className="modal-close" onClick={onClose}>✕</button>
            </div>
            <div className="create-post">
              <form onSubmit={handleSubmit}>
        <div className="post-input-container">
          <span className="user-avatar">👤</span>
          <div className="input-wrapper">
            <textarea
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="Neler oluyor?"
              maxLength={280}
              rows={3}
              className="post-input"
            />
            
            {imagePreview && (
              <div className="image-preview-container">
                <img src={imagePreview} alt="Preview" className="image-preview" />
                <button
                  type="button"
                  onClick={removeImage}
                  className="remove-image-btn"
                  aria-label="Resmi kaldır"
                >
                  ✕
                </button>
              </div>
            )}
          </div>
        </div>
        
        {error && <div className="error-message">{error}</div>}
        
        <div className="post-actions">
          <div className="post-actions-left">
            <input
              ref={fileInputRef}
              type="file"
              accept="image/jpeg,image/jpg,image/png,image/gif,image/webp"
              onChange={handleImageSelect}
              style={{ display: 'none' }}
              id="image-upload"
            />
            <label htmlFor="image-upload" className="image-upload-btn">
              📷
            </label>
          </div>
          
          <div className="post-actions-right">
            <span className="char-count">{content.length}/280</span>
            <button 
              type="submit" 
              disabled={(!content.trim() && !imageFile) || loading || content.length > 280}
              className="post-button"
            >
              {loading ? 'Gönderiliyor...' : 'Gönder'}
            </button>
          </div>
        </div>
      </form>
            </div>
          </div>
        </div>
      )}
      {!onClose && (
        <div className="create-post">
          <form onSubmit={handleSubmit}>
            <div className="post-input-container">
              <span className="user-avatar">👤</span>
              <div className="input-wrapper">
                <textarea
                  value={content}
                  onChange={(e) => setContent(e.target.value)}
                  placeholder="Neler oluyor?"
                  maxLength={280}
                  rows={3}
                  className="post-input"
                />
                
                {imagePreview && (
                  <div className="image-preview-container">
                    <img src={imagePreview} alt="Preview" className="image-preview" />
                    <button
                      type="button"
                      onClick={removeImage}
                      className="remove-image-btn"
                      aria-label="Resmi kaldır"
                    >
                      ✕
                    </button>
                  </div>
                )}
              </div>
            </div>
            
            {error && <div className="error-message">{error}</div>}
            
            <div className="post-actions">
              <div className="post-actions-left">
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/jpg,image/png,image/gif,image/webp"
                  onChange={handleImageSelect}
                  style={{ display: 'none' }}
                  id="image-upload"
                />
                <label htmlFor="image-upload" className="image-upload-btn">
                  📷
                </label>
              </div>
              
              <div className="post-actions-right">
                <button 
                  type="submit" 
                  disabled={(!content.trim() && !imageFile) || loading || content.length > 280}
                  className="post-button"
                >
                  {loading ? 'Gönderiliyor...' : 'Gönder'}
                </button>
              </div>
            </div>
          </form>
        </div>
      )}
    </>
  );
};

export default CreatePost;