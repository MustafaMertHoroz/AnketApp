import React, { useState, useRef } from 'react';
import { pollService } from '../../services/api';
import { uploadImage, STORAGE_BUCKETS } from '../../services/upload';
import './CreatePoll.css';

interface CreatePollProps {
  username: string;
  communityId?: number;
  communityName?: string;
  onPollCreated: () => void;
}

const CreatePoll: React.FC<CreatePollProps> = ({ username, communityId, communityName, onPollCreated }) => {
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [isPrivate, setIsPrivate] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleAddOption = () => {
    if (options.length < 6) {
      setOptions([...options, '']);
    }
  };

  const handleRemoveOption = (index: number) => {
    if (options.length > 2) {
      const newOptions = options.filter((_, i) => i !== index);
      setOptions(newOptions);
    }
  };

  const handleOptionChange = (index: number, value: string) => {
    const newOptions = [...options];
    newOptions[index] = value;
    setOptions(newOptions);
  };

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
    
    const validOptions = options.filter(opt => opt.trim());
    if (validOptions.length < 2) {
      setError('En az 2 seçenek gerekli');
      return;
    }

    setLoading(true);
    setError('');

    try {
      let imageUrl = '';
      
      // Önce resmi Supabase'e yükle
      if (imageFile) {
        const uploadedUrl = await uploadImage(
          imageFile,
          STORAGE_BUCKETS.POLLS,
          username
        );
        
        if (!uploadedUrl) {
          throw new Error('Resim yüklenemedi');
        }
        
        imageUrl = uploadedUrl;
      }
      
      // Sonra anketi oluştur
      const pollData: any = { 
        question, 
        options: validOptions,
        image_url: imageUrl,
        is_private: isPrivate
      };
      
      if (communityId) {
        pollData.community_id = communityId;
      }
      
      await pollService.createPoll(pollData, username);
      
      // Formu temizle
      setQuestion('');
      setOptions(['', '']);
      removeImage();
      setShowForm(false);
      setIsPrivate(false);
      onPollCreated();
    } catch (err: any) {
      console.error('Anket oluşturma hatası:', err);
      setError(err.response?.data?.error || err.message || 'Anket oluşturulamadı');
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = () => {
    setShowForm(false);
    setQuestion('');
    setOptions(['', '']);
    removeImage();
    setError('');
    setIsPrivate(false);
  };

  return (
    <div className="create-poll">
      {!showForm ? (
        <button 
          className="create-poll-button" 
          onClick={() => setShowForm(true)}
        >
          📊 Anket Oluştur
        </button>
      ) : (
        <form onSubmit={handleSubmit} className="poll-form">
          <div className="form-header">
            <h3>Yeni Anket</h3>
            <button 
              type="button" 
              className="close-button"
              onClick={handleCancel}
            >
              ×
            </button>
          </div>

          <div className="form-group">
            <input
              type="text"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Anket sorunuzu yazın"
              maxLength={280}
              required
              className="question-input"
            />
          </div>

          {imagePreview && (
            <div className="poll-image-preview-container">
              <img src={imagePreview} alt="Preview" className="poll-image-preview" />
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

          <div className="options-section">
            <label>Seçenekler</label>
            {options.map((option, index) => (
              <div key={index} className="option-input-group">
                <input
                  type="text"
                  value={option}
                  onChange={(e) => handleOptionChange(index, e.target.value)}
                  placeholder={`Seçenek ${index + 1}`}
                  maxLength={100}
                  className="option-input"
                />
                {options.length > 2 && (
                  <button
                    type="button"
                    onClick={() => handleRemoveOption(index)}
                    className="remove-option"
                  >
                    ×
                  </button>
                )}
              </div>
            ))}
            
            {options.length < 6 && (
              <button
                type="button"
                onClick={handleAddOption}
                className="add-option"
              >
                + Seçenek Ekle
              </button>
            )}
          </div>

          <div className="private-poll-section">
            <label className="checkbox-label">
              <input
                type="checkbox"
                checked={isPrivate}
                onChange={(e) => setIsPrivate(e.target.checked)}
              />
              <span>Özel anket (sadece link ile erişilebilir)</span>
            </label>
          </div>

          {error && <div className="error-message">{error}</div>}

          <div className="form-actions">
            <div className="form-actions-left">
              <input
                ref={fileInputRef}
                type="file"
                accept="image/jpeg,image/jpg,image/png,image/gif,image/webp"
                onChange={handleImageSelect}
                style={{ display: 'none' }}
                id="poll-image-upload"
              />
              <label htmlFor="poll-image-upload" className="image-upload-btn">
                📷
              </label>
            </div>
            
            <div className="form-actions-right">
              <button 
                type="button" 
                onClick={handleCancel}
                className="cancel-button"
              >
                İptal
              </button>
              <button 
                type="submit" 
                disabled={loading || !question.trim()}
                className="submit-button"
              >
                {loading ? 'Oluşturuluyor...' : 'Anketi Yayınla'}
              </button>
            </div>
          </div>
        </form>
      )}
    </div>
  );
};

export default CreatePoll;