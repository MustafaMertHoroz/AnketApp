import React from 'react';
import { Link } from 'react-router-dom';
import { Community } from '../../services/api';
import './CommunityItem.css';

interface CommunityItemProps {
  community: Community;
  currentUser: string | null;
  onJoinToggle: (communityId: number, isMember: boolean) => void;
}

const CommunityItem: React.FC<CommunityItemProps> = ({ community, currentUser, onJoinToggle }) => {
  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    return date.toLocaleDateString('tr-TR', { 
      year: 'numeric', 
      month: 'long', 
      day: 'numeric' 
    });
  };

  return (
    <div className="community-item">
      <div className="community-header">
        <Link to={`/community/${community.id}`} className="community-link">
          <h3 className="community-name">{community.name}</h3>
        </Link>
        {community.is_private && (
          <span className="private-badge">🔒 Özel</span>
        )}
      </div>
      
      <p className="community-description">{community.description}</p>
      
      <div className="community-info">
        <div className="community-stats">
          <span className="stat-item">
            <span className="stat-icon">👥</span>
            <span className="stat-value">{community.member_count} üye</span>
          </span>
          <span className="stat-item">
            <span className="stat-icon">📅</span>
            <span className="stat-value">{formatDate(community.created_at)}</span>
          </span>
          <span className="stat-item">
            <span className="stat-icon">👤</span>
            <span className="stat-value">@{community.creator_username}</span>
          </span>
        </div>
        
        {currentUser && (
          <button 
            className={`join-toggle-btn ${community.is_member ? 'member' : ''}`}
            onClick={() => onJoinToggle(community.id, community.is_member)}
          >
            {community.is_member ? (
              <>
                <span className="btn-icon">✓</span>
                <span>Üye</span>
              </>
            ) : (
              <>
                <span className="btn-icon">+</span>
                <span>Katıl</span>
              </>
            )}
          </button>
        )}
      </div>
    </div>
  );
};

export default CommunityItem;