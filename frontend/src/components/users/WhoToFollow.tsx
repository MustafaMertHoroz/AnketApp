import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { getImageUrl } from '../../utils/imageUrl';
import './WhoToFollow.css';

interface SuggestedUser {
  id: number;
  username: string;
  avatar_url?: string;
  follower_count: number;
}

const WhoToFollow: React.FC = () => {
  const [users, setUsers] = useState<SuggestedUser[]>([]);
  const currentUser = localStorage.getItem('username');

  useEffect(() => {
    // TODO: API call to fetch suggested users
    setUsers([
      { id: 1, username: 'teknoloji_guru', follower_count: 3420 },
      { id: 2, username: 'kitap_kurdu', follower_count: 2150 },
      { id: 3, username: 'sinema_asigi', follower_count: 5670 },
    ]);
  }, []);

  return (
    <div className="who-to-follow-widget">
      <h3 className="widget-title">Kimi Takip Etmeli</h3>
      <div className="users-list">
        {users.map(user => (
          <div key={user.id} className="user-item">
            <Link to={`/profile/${user.username}`} className="user-info">
              <span className="user-avatar">
                {user.avatar_url ? (
                  <img src={getImageUrl(user.avatar_url)} alt={user.username} />
                ) : '👤'}
              </span>
              <div className="user-details">
                <div className="username">@{user.username}</div>
                <div className="follower-count">{user.follower_count} takipçi</div>
              </div>
            </Link>
            {currentUser && currentUser !== user.username && (
              <button className="follow-btn">
                Takip Et
              </button>
            )}
          </div>
        ))}
      </div>
      <Link to="/users" className="view-all-link">
        Daha Fazla Göster →
      </Link>
    </div>
  );
};

export default WhoToFollow;