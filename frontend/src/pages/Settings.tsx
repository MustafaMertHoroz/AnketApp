import React, { useState, useEffect } from 'react';
import { userService } from '../services/api';
import './Settings.css';

interface UserSettings {
  profile_privacy: 'public' | 'followers' | 'private';
}

const Settings: React.FC = () => {
  const [profilePrivacy, setProfilePrivacy] = useState<'public' | 'followers' | 'private'>('public');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');
  
  const currentUser = localStorage.getItem('username');

  useEffect(() => {
    fetchSettings();
  }, []);

  const fetchSettings = async () => {
    try {
      if (!currentUser) {
        console.error('No current user found');
        setLoading(false);
        return;
      }
      
      console.log('Fetching settings for user:', currentUser);
      const settings = await userService.getSettings(currentUser);
      console.log('Settings received:', settings);
      setProfilePrivacy(settings.profile_privacy as 'public' | 'followers' | 'private');
      setLoading(false);
    } catch (error) {
      console.error('Error fetching settings:', error);
      setLoading(false);
    }
  };

  const handleSaveSettings = async () => {
    setSaving(true);
    setMessage('');
    
    try {
      if (!currentUser) {
        console.error('No current user found');
        setMessage('Kullanıcı bilgisi bulunamadı.');
        setSaving(false);
        return;
      }
      
      console.log('Saving settings for user:', currentUser);
      console.log('Privacy setting to save:', profilePrivacy);
      
      await userService.updateSettings(currentUser, {
        profile_privacy: profilePrivacy
      });
      
      console.log('Settings saved successfully');
      setMessage('Ayarlar başarıyla kaydedildi!');
      setTimeout(() => setMessage(''), 3000);
    } catch (error) {
      console.error('Error saving settings:', error);
      setMessage('Ayarlar kaydedilemedi. Lütfen tekrar deneyin.');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="settings-loading">Yükleniyor...</div>;
  }

  return (
    <div className="settings-container">
      <h1 className="settings-title">Ayarlar</h1>

      <div className="settings-section">
        <h2 className="section-title">Gizlilik Ayarları</h2>
        
        <div className="setting-item">
          <div className="setting-info">
            <h3>Profil Görünürlüğü</h3>
            <p>Profilinizi kimler görebilir?</p>
          </div>
          
          <div className="privacy-options">
            <label className="privacy-option">
              <input
                type="radio"
                name="privacy"
                value="public"
                checked={profilePrivacy === 'public'}
                onChange={() => setProfilePrivacy('public')}
              />
              <div className="option-content">
                <span className="option-icon">🌍</span>
                <div>
                  <div className="option-title">Herkese Açık</div>
                  <div className="option-description">Herkes profilinizi görebilir</div>
                </div>
              </div>
            </label>

            <label className="privacy-option">
              <input
                type="radio"
                name="privacy"
                value="followers"
                checked={profilePrivacy === 'followers'}
                onChange={() => setProfilePrivacy('followers')}
              />
              <div className="option-content">
                <span className="option-icon">👥</span>
                <div>
                  <div className="option-title">Takipçilere Açık</div>
                  <div className="option-description">Sadece takipçileriniz profilinizi görebilir</div>
                </div>
              </div>
            </label>

            <label className="privacy-option">
              <input
                type="radio"
                name="privacy"
                value="private"
                checked={profilePrivacy === 'private'}
                onChange={() => setProfilePrivacy('private')}
              />
              <div className="option-content">
                <span className="option-icon">🔒</span>
                <div>
                  <div className="option-title">Gizli</div>
                  <div className="option-description">Kimse profilinizi göremez</div>
                </div>
              </div>
            </label>
          </div>
        </div>
      </div>

      {message && (
        <div className={`message ${message.includes('başarıyla') ? 'success' : 'error'}`}>
          {message}
        </div>
      )}

      <div className="settings-actions">
        <button 
          className="save-button"
          onClick={handleSaveSettings}
          disabled={saving}
        >
          {saving ? 'Kaydediliyor...' : 'Kaydet'}
        </button>
      </div>
    </div>
  );
};

export default Settings;