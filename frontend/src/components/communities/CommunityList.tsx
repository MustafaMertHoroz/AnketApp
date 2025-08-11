import React from 'react';
import { Community } from '../../services/api';
import CommunityItem from './CommunityItem';
import './CommunityList.css';

interface CommunityListProps {
  communities: Community[];
  currentUser: string | null;
  onJoinToggle: (communityId: number, isMember: boolean) => void;
}

const CommunityList: React.FC<CommunityListProps> = ({ communities, currentUser, onJoinToggle }) => {
  if (!communities || communities.length === 0) {
    return (
      <div className="empty-communities">
        <div className="empty-icon">🏘️</div>
        <p>Henüz topluluk bulunmuyor</p>
        {currentUser && (
          <p className="empty-hint">İlk topluluğu sen oluştur!</p>
        )}
      </div>
    );
  }

  return (
    <div className="community-list">
      {communities.map(community => (
        <CommunityItem
          key={community.id}
          community={community}
          currentUser={currentUser}
          onJoinToggle={onJoinToggle}
        />
      ))}
    </div>
  );
};

export default CommunityList;