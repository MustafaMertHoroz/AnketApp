import React, { useState } from 'react';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import './Sidebar.css';

interface SidebarProps {
  isLoggedIn: boolean;
  username?: string;
  userAvatar?: string;
  onLogout: () => void;
}

const Sidebar: React.FC<SidebarProps> = ({ isLoggedIn, username, userAvatar, onLogout }) => {
  const [language, setLanguage] = useState('TR');
  const navigate = useNavigate();
  const location = useLocation();

  const handleLanguageChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    setLanguage(e.target.value);
  };

  const handleLogout = () => {
    onLogout();
    navigate('/');
  };

  const handleBrandClick = (e: React.MouseEvent) => {
    e.preventDefault();
    if (location.pathname === '/') {
      // Ana sayfadaysa en üste kaydır
      window.scrollTo({ top: 0, behavior: 'smooth' });
    } else {
      // Başka sayfadaysa ana sayfaya git
      navigate('/');
    }
  };

  return (
    <div className="sidebar">
      <div className="sidebar-header">
        <a href="/" className="sidebar-brand" onClick={handleBrandClick}>
          <span className="logo">🎯</span>
          <span className="brand-text">CrowdAsk</span>
        </a>
      </div>

      <div className="sidebar-content">
        {isLoggedIn ? (
          <div className="user-section">
            <Link to={`/profile/${username}`} className="user-info">
              {userAvatar ? (
                <img 
                  src={userAvatar.startsWith('http') ? userAvatar : `http://localhost:8080${encodeURI(userAvatar)}`} 
                  alt={username} 
                  className="user-avatar" 
                />
              ) : (
                <span className="user-icon">👤</span>
              )}
              <span className="username">{username}</span>
            </Link>
          </div>
        ) : null}

        <nav className="sidebar-nav">
          <Link to="/" className={`nav-item ${location.pathname === '/' ? 'active' : ''}`}>
            <span className="nav-icon">🏠</span>
            <span className="nav-text">Ana Sayfa</span>
          </Link>

          <Link to="/serial-polls" className={`nav-item ${location.pathname === '/serial-polls' ? 'active' : ''}`}>
            <span className="nav-icon">⚡</span>
            <span className="nav-text">Seri Anketler</span>
          </Link>

          {!isLoggedIn && (
            <>
              <Link to="/login" className={`nav-item ${location.pathname === '/login' ? 'active' : ''}`}>
                <span className="nav-icon">🔑</span>
                <span className="nav-text">Giriş Yap</span>
              </Link>
              <Link to="/register" className={`nav-item ${location.pathname === '/register' ? 'active' : ''}`}>
                <span className="nav-icon">✏️</span>
                <span className="nav-text">Kayıt Ol</span>
              </Link>
            </>
          )}

          {isLoggedIn && (
            <>
              <Link 
                to={`/profile/${username}?tab=polls`} 
                className={`nav-item ${location.pathname === `/profile/${username}` && location.search === '?tab=polls' ? 'active' : ''}`}
              >
                <span className="nav-icon">📋</span>
                <span className="nav-text">Anketlerim</span>
              </Link>
              <Link 
                to="/communities" 
                className={`nav-item ${location.pathname === '/communities' ? 'active' : ''}`}
              >
                <span className="nav-icon">👥</span>
                <span className="nav-text">Topluluklar</span>
              </Link>
              <Link 
                to="/settings" 
                className={`nav-item ${location.pathname === '/settings' ? 'active' : ''}`}
              >
                <span className="nav-icon">⚙️</span>
                <span className="nav-text">Ayarlar</span>
              </Link>
            </>
          )}
        </nav>
      </div>

      <div className="sidebar-footer">
        <div className="language-section">
          <select 
            className="language-selector" 
            value={language} 
            onChange={handleLanguageChange}
          >
            <option value="TR">TR</option>
            <option value="EN">EN</option>
          </select>
        </div>

        {isLoggedIn && (
          <button className="logout-button" onClick={handleLogout}>
            <span className="nav-icon">🚪</span>
            <span className="nav-text">Çıkış Yap</span>
          </button>
        )}
      </div>
    </div>
  );
};

export default Sidebar;