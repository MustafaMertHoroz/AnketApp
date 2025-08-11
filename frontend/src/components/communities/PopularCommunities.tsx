import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import './PopularCommunities.css';

interface Community {
  id: number;
  name: string;
  member_count: number;
}

const PopularCommunities: React.FC = () => {
  const [communities, setCommunities] = useState<Community[]>([]);

  useEffect(() => {
    // TODO: API call to fetch popular communities
    setCommunities([
      { id: 1, name: 'Teknoloji Tutkunları', member_count: 1250 },
      { id: 2, name: 'Kitap Kulübü', member_count: 850 },
      { id: 3, name: 'Film Severler', member_count: 2100 },
      { id: 4, name: 'Müzik Dünyası', member_count: 1750 },
      { id: 5, name: 'Spor Meraklıları', member_count: 3200 },
    ]);
  }, []);

  return (
    <div className="popular-communities-widget">
      <h3 className="widget-title">Popüler Topluluklar</h3>
      <div className="communities-list">
        {communities.slice(0, 3).map(community => (
          <div key={community.id} className="community-item">
            <div className="community-info">
              <span className="community-icon">👥</span>
              <div>
                <div className="community-name">{community.name}</div>
                <div className="community-members">{community.member_count} üye</div>
              </div>
            </div>
          </div>
        ))}
      </div>
      <Link to="/communities" className="view-all-link">
        Tümünü Gör →
      </Link>
    </div>
  );
};

export default PopularCommunities;