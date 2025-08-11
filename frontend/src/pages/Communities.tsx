import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { communityService, Community } from '../services/api';
import './Communities.css';

interface CommunitiesProps {
  currentUsername?: string;
}

const Communities: React.FC<CommunitiesProps> = ({ currentUsername }) => {
  const [communities, setCommunities] = useState<Community[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [newCommunity, setNewCommunity] = useState({
    name: '',
    description: '',
    is_private: false
  });

  useEffect(() => {
    loadCommunities();
  }, []);

  const loadCommunities = async () => {
    try {
      setLoading(true);
      const response = await communityService.getCommunities();
      setCommunities(response.communities);
    } catch (err) {
      setError('Topluluklar yüklenemedi');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateCommunity = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!currentUsername) {
      alert('Topluluk oluşturmak için giriş yapmalısınız');
      return;
    }

    try {
      await communityService.createCommunity(
        newCommunity.name,
        newCommunity.description,
        newCommunity.is_private,
        currentUsername
      );
      setShowCreateForm(false);
      setNewCommunity({ name: '', description: '', is_private: false });
      loadCommunities();
    } catch (err) {
      alert('Topluluk oluşturulamadı');
    }
  };

  const handleJoinCommunity = async (communityId: number) => {
    if (!currentUsername) {
      alert('Topluluğa katılmak için giriş yapmalısınız');
      return;
    }

    try {
      await communityService.joinCommunity(communityId, currentUsername);
      loadCommunities();
    } catch (err) {
      alert('Topluluğa katılınamadı');
    }
  };

  if (loading) {
    return <div className="loading">Yükleniyor...</div>;
  }

  if (error) {
    return <div className="error">{error}</div>;
  }

  return (
    <div className="communities-container">
      <div className="communities-header">
        <h2>Topluluklar</h2>
        {currentUsername && (
          <button 
            className="create-community-btn"
            onClick={() => setShowCreateForm(!showCreateForm)}
          >
            {showCreateForm ? 'İptal' : 'Topluluk Oluştur'}
          </button>
        )}
      </div>

      {showCreateForm && (
        <div className="create-community-form">
          <form onSubmit={handleCreateCommunity}>
            <input
              type="text"
              placeholder="Topluluk adı"
              value={newCommunity.name}
              onChange={(e) => setNewCommunity({ ...newCommunity, name: e.target.value })}
              required
              maxLength={50}
            />
            <textarea
              placeholder="Açıklama"
              value={newCommunity.description}
              onChange={(e) => setNewCommunity({ ...newCommunity, description: e.target.value })}
              required
              maxLength={200}
              rows={3}
            />
            <label className="private-checkbox">
              <input
                type="checkbox"
                checked={newCommunity.is_private}
                onChange={(e) => setNewCommunity({ ...newCommunity, is_private: e.target.checked })}
              />
              Özel topluluk
            </label>
            <button type="submit" className="submit-btn">Oluştur</button>
          </form>
        </div>
      )}

      <div className="communities-grid">
        {communities.map((community) => (
          <div key={community.id} className="community-card">
            <Link to={`/community/${community.id}`} className="community-link">
              <div>
                <h3>{community.name}</h3>
                <p>{community.description}</p>
              </div>
              <div className="community-stats">
                <span>👥 {community.member_count} üye</span>
                <span>📝 {community.post_count} gönderi</span>
              </div>
            </Link>
            {currentUsername && !community.is_member && (
              <button 
                className="join-btn"
                onClick={() => handleJoinCommunity(community.id)}
              >
                Katıl
              </button>
            )}
            {community.is_member && (
              <span className="member-badge">✓ Üye</span>
            )}
          </div>
        ))}
      </div>

      {communities.length === 0 && (
        <div className="empty-state">
          <p>Henüz hiç topluluk yok.</p>
          {currentUsername && <p>İlk topluluğu sen oluştur!</p>}
        </div>
      )}
    </div>
  );
};

export default Communities;