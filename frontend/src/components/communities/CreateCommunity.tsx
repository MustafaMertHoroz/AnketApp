import React, { useState } from 'react';
import { communityService, Community } from '../../services/api';
import './CreateCommunity.css';

interface CreateCommunityProps {
  currentUser: string;
  onClose: () => void;
  onCommunityCreated: (community: Community) => void;
}

const CreateCommunity: React.FC<CreateCommunityProps> = ({ currentUser, onClose, onCommunityCreated }) => {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [isPrivate, setIsPrivate] = useState(false);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!name.trim() || !description.trim()) {
      setError('Lütfen tüm alanları doldurun');
      return;
    }

    setCreating(true);
    setError('');

    try {
      const newCommunity = await communityService.createCommunity(
        name.trim(),
        description.trim(),
        isPrivate,
        currentUser
      );
      
      onCommunityCreated(newCommunity);
    } catch (err: any) {
      console.error('Error creating community:', err);
      setError(err.response?.data?.error || 'Topluluk oluşturulurken bir hata oluştu');
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="create-community-modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h2>Yeni Topluluk Oluştur</h2>
          <button className="close-btn" onClick={onClose}>×</button>
        </div>

        <form onSubmit={handleSubmit} className="create-community-form">
          <div className="form-group">
            <label htmlFor="name">Topluluk Adı</label>
            <input
              id="name"
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Örn: Teknoloji Meraklıları"
              maxLength={50}
              required
            />
            <span className="char-count">{name.length}/50</span>
          </div>

          <div className="form-group">
            <label htmlFor="description">Açıklama</label>
            <textarea
              id="description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Topluluğunuz hakkında kısa bir açıklama yazın..."
              maxLength={200}
              rows={4}
              required
            />
            <span className="char-count">{description.length}/200</span>
          </div>

          <div className="form-group">
            <label className="checkbox-label">
              <input
                type="checkbox"
                checked={isPrivate}
                onChange={(e) => setIsPrivate(e.target.checked)}
              />
              <span className="checkbox-text">
                <span className="checkbox-icon">🔒</span>
                Özel topluluk (Sadece davet edilenler katılabilir)
              </span>
            </label>
          </div>

          {error && (
            <div className="error-message">
              {error}
            </div>
          )}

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
              className="create-btn"
              disabled={creating || !name.trim() || !description.trim()}
            >
              {creating ? 'Oluşturuluyor...' : 'Oluştur'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default CreateCommunity;