import React, { useState } from 'react';
import axios from 'axios';
import { API_BASE_URL } from '../../config/api';
import { uploadImage, STORAGE_BUCKETS } from '../../services/upload';
import './CreatePollModal.css';

interface CreatePollModalProps {
  onClose: () => void;
  onPollCreated: () => void;
}

const CreatePollModal: React.FC<CreatePollModalProps> = ({ onClose, onPollCreated }) => {
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState('');
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string>('');
  const [uploadingImage, setUploadingImage] = useState(false);

  const currentUsername = localStorage.getItem('username');

  const handleAddOption = () => {
    if (options.length < 6) {
      setOptions([...options, '']);
    }
  };

  const handleRemoveOption = (index: number) => {
    if (options.length > 2) {
      setOptions(options.filter((_, i) => i !== index));
    }
  };

  const handleOptionChange = (index: number, value: string) => {
    const newOptions = [...options];
    newOptions[index] = value;
    setOptions(newOptions);
  };

  const handleImageChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      if (file.size > 5 * 1024 * 1024) {
        setError('Dosya boyutu 5MB\'dan küçük olmalıdır');
        return;
      }
      
      setImageFile(file);
      const reader = new FileReader();
      reader.onloadend = () => {
        setImagePreview(reader.result as string);
      };
      reader.readAsDataURL(file);
    }
  };

  const handleRemoveImage = () => {
    setImageFile(null);
    setImagePreview('');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!question.trim()) {
      setError('Lütfen bir soru girin');
      return;
    }

    const validOptions = options.filter(opt => opt.trim());
    if (validOptions.length < 2) {
      setError('En az 2 seçenek girmelisiniz');
      return;
    }

    setCreating(true);
    setError('');

    try {
      let imageUrl = '';
      
      if (imageFile) {
        setUploadingImage(true);
        const uploadedUrl = await uploadImage(
          imageFile,
          STORAGE_BUCKETS.POLLS,
          currentUsername || 'anonymous'
        );
        
        if (!uploadedUrl) {
          throw new Error('Resim yüklenemedi');
        }
        
        imageUrl = uploadedUrl;
        setUploadingImage(false);
      }

      await axios.post(`${API_BASE_URL}/polls`, {
        question: question.trim(),
        options: validOptions,
        image_url: imageUrl
      }, {
        headers: {
          'X-Username': currentUsername || ''
        }
      });
      
      onPollCreated();
    } catch (err: any) {
      setError(err.response?.data?.error || 'Anket oluşturulurken bir hata oluştu');
      setCreating(false);
      setUploadingImage(false);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="create-poll-modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h2>Yeni Anket Oluştur</h2>
          <button className="close-btn" onClick={onClose}>×</button>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="question">Anket Sorusu</label>
            <textarea
              id="question"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Anket sorunuzu yazın..."
              maxLength={300}
              rows={3}
              required
            />
            <span className="char-count">{question.length}/300</span>
          </div>

          <div className="form-group">
            <label>Fotoğraf (İsteğe bağlı)</label>
            {imagePreview ? (
              <div className="image-preview-container">
                <img src={imagePreview} alt="Preview" className="image-preview" />
                <button
                  type="button"
                  className="remove-image-btn"
                  onClick={handleRemoveImage}
                >
                  ×
                </button>
              </div>
            ) : (
              <div className="image-upload-area">
                <input
                  type="file"
                  id="poll-image"
                  accept="image/*"
                  onChange={handleImageChange}
                  style={{ display: 'none' }}
                />
                <label htmlFor="poll-image" className="image-upload-label">
                  📷 Fotoğraf Ekle
                </label>
              </div>
            )}
          </div>

          <div className="form-group">
            <label>Seçenekler</label>
            {options.map((option, index) => (
              <div key={index} className="option-input-group">
                <input
                  type="text"
                  value={option}
                  onChange={(e) => handleOptionChange(index, e.target.value)}
                  placeholder={`Seçenek ${index + 1}`}
                  maxLength={100}
                />
                {options.length > 2 && (
                  <button
                    type="button"
                    className="remove-option-btn"
                    onClick={() => handleRemoveOption(index)}
                  >
                    ×
                  </button>
                )}
              </div>
            ))}
            
            {options.length < 6 && (
              <button
                type="button"
                className="add-option-btn"
                onClick={handleAddOption}
              >
                + Seçenek Ekle
              </button>
            )}
          </div>

          {error && <div className="error-message">{error}</div>}

          <div className="modal-actions">
            <button
              type="button"
              className="cancel-btn"
              onClick={onClose}
              disabled={creating}
            >
              İptal
            </button>
            <button
              type="submit"
              className="submit-btn"
              disabled={creating}
            >
              {creating ? 'Oluşturuluyor...' : 'Anket Oluştur'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default CreatePollModal;