import React, { useState, useEffect } from 'react';
import { useParams, useLocation } from 'react-router-dom';
import axios from 'axios';
import PostList from '../components/posts/PostList';
import PollList from '../components/poll/PollList';
import AttributeSelectionModal from '../components/attributes/AttributeSelectionModal';
import { API_BASE_URL } from '../config/api';
import { uploadImage, STORAGE_BUCKETS } from '../services/upload';
import { Post, Poll, UserProfile, userService } from '../services/api';
import { getImageUrl } from '../utils/imageUrl';
import '../styles/Profile.css';

const Profile: React.FC = () => {
  const { username } = useParams<{ username: string }>();
  const location = useLocation();
  const [profile, setProfile] = useState<UserProfile | null>(null);
  const [posts, setPosts] = useState<Post[]>([]);
  const [polls, setPolls] = useState<Poll[]>([]);
  const [activeTab, setActiveTab] = useState<'posts' | 'polls'>('posts');
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState(false);
  const [bio, setBio] = useState('');
  const [avatarFile, setAvatarFile] = useState<File | null>(null);
  const [avatarPreview, setAvatarPreview] = useState<string>('');
  const [userAttributes, setUserAttributes] = useState<any[]>([]);
  const [showAttributeModal, setShowAttributeModal] = useState(false);
  const [privacyError, setPrivacyError] = useState<string | null>(null);
  const [isPrivateProfile, setIsPrivateProfile] = useState(false);

  const currentUser = localStorage.getItem('username');
  const isOwnProfile = currentUser === username;

  useEffect(() => {
    const params = new URLSearchParams(location.search);
    const tab = params.get('tab');
    if (tab === 'polls') {
      setActiveTab('polls');
    }
  }, [location]);

  useEffect(() => {
    if (username) {
      fetchProfile();
    }
  }, [username]);

  useEffect(() => {
    if (profile && !privacyError) {
      fetchUserPosts();
      fetchUserPolls();
      fetchUserAttributes();
    }
  }, [profile, privacyError]);

  const fetchProfile = async () => {
    try {
      const data = await userService.getProfile(username!, currentUser || undefined);
      setProfile(data);
      setBio(data.bio || '');
      setPrivacyError(null);
      setIsPrivateProfile(false);
      setLoading(false);
    } catch (error: any) {
      console.error('Error fetching profile:', error);
      if (error.response?.status === 403) {
        const errorMessage = error.response.data.error || 'Bu profile erişiminiz yok';
        if (errorMessage.includes('private') || errorMessage.includes('gizli')) {
          // Profile is private, show limited view
          setIsPrivateProfile(true);
          setProfile({
            id: 0,
            username: username!,
            post_count: 0,
            poll_count: 0,
            follower_count: 0,
            following_count: 0,
            is_following: false,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          });
          setPrivacyError(null);
        } else {
          setPrivacyError(errorMessage);
        }
      }
      setLoading(false);
    }
  };

  const handleFollow = async () => {
    if (!currentUser || !profile) return;
    
    try {
      const response = await userService.followUser(profile.username, currentUser);
      setProfile({
        ...profile,
        is_following: response.is_following,
        follower_count: response.is_following 
          ? profile.follower_count + 1 
          : profile.follower_count - 1
      });
    } catch (error) {
      console.error('Error following/unfollowing user:', error);
    }
  };

  const fetchUserPosts = async () => {
    try {
      const response = await axios.get(`${API_BASE_URL}/posts/user/${username}`, {
        headers: {
          'X-Username': currentUser || ''
        }
      });
      setPosts(response.data.posts || []);
    } catch (error) {
      console.error('Error fetching user posts:', error);
    }
  };

  const fetchUserPolls = async () => {
    try {
      const response = await axios.get(`${API_BASE_URL}/polls/user/${username}`, {
        headers: {
          'X-Username': currentUser || ''
        }
      });
      setPolls(response.data.polls || []);
    } catch (error) {
      console.error('Error fetching user polls:', error);
    }
  };

  const fetchUserAttributes = async () => {
    try {
      console.log('Fetching attributes for user:', username);
      const response = await axios.get(`${API_BASE_URL}/attributes/user/${username}`);
      console.log('User attributes response:', response.data);
      console.log('Response data type:', typeof response.data);
      console.log('Is array?', Array.isArray(response.data));
      console.log('Response keys:', response.data ? Object.keys(response.data) : 'null');
      
      // Check if response.data is an array
      if (Array.isArray(response.data)) {
        console.log('Setting attributes from array, length:', response.data.length);
        setUserAttributes(response.data);
      } else if (response.data && Array.isArray(response.data.attributes)) {
        console.log('Setting attributes from response.data.attributes, length:', response.data.attributes.length);
        setUserAttributes(response.data.attributes);
      } else {
        console.warn('Unexpected attributes response format:', response.data);
        setUserAttributes([]);
      }
    } catch (error: any) {
      console.error('Error fetching user attributes:', error);
      // Don't clear attributes on error - they might just not be set yet
      if (error.response?.status !== 404) {
        setUserAttributes([]);
      }
    }
  };

  const handleEditProfile = () => {
    setEditing(true);
    setAvatarPreview(profile?.avatar_url ? getImageUrl(profile.avatar_url) : '');
  };

  const handleCancelEdit = () => {
    setEditing(false);
    setBio(profile?.bio || '');
    setAvatarFile(null);
    setAvatarPreview(profile?.avatar_url ? getImageUrl(profile.avatar_url) : '');
  };

  const handleAvatarChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      // If not editing and it's initial upload, upload immediately
      if (!editing && isOwnProfile && !profile?.avatar_url) {
        try {
          const uploadedUrl = await uploadImage(
            file,
            STORAGE_BUCKETS.AVATARS,
            currentUser || 'anonymous'
          );
          
          if (uploadedUrl) {
            await axios.put(`${API_BASE_URL}/users/profile`, {
              bio: bio,
              avatar_url: uploadedUrl
            }, {
              headers: {
                'X-Username': currentUser || ''
              }
            });
            fetchProfile();
            // Update parent component's avatar
            window.location.reload();
          }
        } catch (error) {
          console.error('Error uploading avatar:', error);
        }
      } else {
        // If editing, just preview
        setAvatarFile(file);
        const reader = new FileReader();
        reader.onloadend = () => {
          setAvatarPreview(reader.result as string);
        };
        reader.readAsDataURL(file);
      }
    }
  };

  const handleSaveProfile = async () => {
    try {
      if (avatarFile) {
        const uploadedUrl = await uploadImage(
          avatarFile,
          STORAGE_BUCKETS.AVATARS,
          currentUser || 'anonymous'
        );
        
        if (uploadedUrl) {
          await axios.put(`${API_BASE_URL}/users/profile`, {
            bio: bio,
            avatar_url: uploadedUrl
          }, {
            headers: {
              'X-Username': currentUser || ''
            }
          });
        }
      } else {
        await axios.put(`${API_BASE_URL}/users/profile`, {
          bio: bio
        }, {
          headers: {
            'X-Username': currentUser || ''
          }
        });
      }

      setEditing(false);
      fetchProfile();
    } catch (error) {
      console.error('Error updating profile:', error);
    }
  };

  const handlePostUpdate = () => {
    fetchUserPosts();
  };

  const handlePollUpdate = () => {
    fetchUserPolls();
  };

  if (loading) {
    return <div className="profile-loading">Yükleniyor...</div>;
  }

  if (privacyError) {
    return (
      <div className="profile-privacy-error">
        <div className="privacy-icon">🔒</div>
        <h2>{privacyError}</h2>
        {privacyError.includes('takipçi') && currentUser && (
          <button 
            className="follow-to-view-btn"
            onClick={async () => {
              try {
                await userService.followUser(username!, currentUser);
                fetchProfile();
              } catch (err) {
                console.error('Error following:', err);
              }
            }}
          >
            Takip Et ve Profili Gör
          </button>
        )}
      </div>
    );
  }

  if (!profile) {
    return <div className="profile-not-found">Kullanıcı bulunamadı</div>;
  }

  return (
    <div className="profile-container">
      {isPrivateProfile && (
        <div className="privacy-notice">
          <span className="privacy-icon">🔒</span>
          <span>Bu hesap gizli</span>
        </div>
      )}
      <div className="profile-header">
        <div className="profile-cover"></div>
        <div className="profile-info">
          <div className="profile-avatar-section">
            {editing ? (
              <div className="avatar-edit-container">
                <img 
                  src={avatarPreview || (profile.avatar_url ? getImageUrl(profile.avatar_url) : '/default-avatar.svg')} 
                  alt={profile.username} 
                  className="profile-avatar"
                />
                <input
                  type="file"
                  id="avatar-upload"
                  accept="image/*"
                  onChange={handleAvatarChange}
                  style={{ display: 'none' }}
                />
                <label htmlFor="avatar-upload" className="avatar-upload-btn">
                  Fotoğraf Değiştir
                </label>
              </div>
            ) : (
              <>
                <img 
                  src={isPrivateProfile ? '/default-avatar.svg' : (profile.avatar_url ? getImageUrl(profile.avatar_url) : '/default-avatar.svg')} 
                  alt={profile.username} 
                  className="profile-avatar"
                />
                {isOwnProfile && !profile.avatar_url && (
                  <>
                    <input
                      type="file"
                      id="avatar-upload-initial"
                      accept="image/*"
                      onChange={handleAvatarChange}
                      style={{ display: 'none' }}
                    />
                    <label htmlFor="avatar-upload-initial" className="avatar-upload-btn initial-upload">
                      Fotoğraf Ekle
                    </label>
                  </>
                )}
              </>
            )}
          </div>
          
          <div className="profile-details">
            <div className="profile-name-section">
              <h1 className="profile-username">@{profile.username}</h1>
              {isOwnProfile && !editing && (
                <button onClick={handleEditProfile} className="edit-profile-btn">
                  Profili Düzenle
                </button>
              )}
              {!isOwnProfile && currentUser && (
                <button 
                  onClick={handleFollow} 
                  className={`follow-btn ${profile.is_following ? 'following' : ''}`}
                >
                  {profile.is_following ? 'Takibi Bırak' : 'Takip Et'}
                </button>
              )}
            </div>
            
            {editing ? (
              <div className="bio-edit-section">
                <textarea
                  value={bio}
                  onChange={(e) => setBio(e.target.value)}
                  placeholder="Biyografi ekle..."
                  className="bio-textarea"
                  maxLength={160}
                />
                <div className="edit-actions">
                  <button onClick={handleSaveProfile} className="save-btn">Kaydet</button>
                  <button onClick={handleCancelEdit} className="cancel-btn">İptal</button>
                </div>
              </div>
            ) : (
              !isPrivateProfile && <p className="profile-bio">{profile.bio || 'Henüz biyografi eklenmemiş.'}</p>
            )}
            
            {!isPrivateProfile && (
              <div className="profile-personal-info">
                {profile.gender && (
                  <span className="info-item">
                    <span className="info-icon">{profile.gender === 'male' ? '♂️' : profile.gender === 'female' ? '♀️' : '⚧'}</span>
                    <span className="info-text">
                      {profile.gender === 'male' ? 'Erkek' : profile.gender === 'female' ? 'Kadın' : 'Diğer'}
                    </span>
                  </span>
                )}
                {profile.age !== undefined && (
                  <span className="info-item">
                    <span className="info-icon">🎂</span>
                    <span className="info-text">{profile.age} yaşında</span>
                  </span>
                )}
              </div>
            )}
            
            {!isPrivateProfile && (
              userAttributes.length > 0 ? (
                <div className="profile-attributes">
                  {userAttributes.map((attr, index) => (
                    <div 
                      key={index} 
                      className="attribute-badge"
                      style={{ backgroundColor: `${attr.color}20`, borderColor: attr.color }}
                    >
                      <span className="badge-icon">{attr.icon}</span>
                      <span className="badge-text">{attr.attribute}</span>
                    </div>
                  ))}
                  {isOwnProfile && (
                    <button 
                      className="edit-attributes-btn"
                      onClick={() => setShowAttributeModal(true)}
                    >
                      Düzenle
                    </button>
                  )}
                </div>
              ) : (
                isOwnProfile && (
                  <div className="no-attributes-section">
                    <p className="no-attributes-text">Henüz kendinizi tanımlamamışsınız</p>
                    <button 
                      className="define-yourself-btn"
                      onClick={() => setShowAttributeModal(true)}
                    >
                      <span className="btn-icon">✨</span>
                      Kendini Tanımla
                    </button>
                  </div>
                )
              )
            )}
            
            {!isPrivateProfile && (
              <div className="profile-stats">
                <div className="stat-item">
                  <span className="stat-value">{profile.post_count}</span>
                  <span className="stat-label">Gönderi</span>
                </div>
                <div className="stat-item">
                  <span className="stat-value">{profile.poll_count}</span>
                  <span className="stat-label">Anket</span>
                </div>
                <div className="stat-item">
                  <span className="stat-value">{profile.follower_count}</span>
                  <span className="stat-label">Takipçi</span>
                </div>
                <div className="stat-item">
                  <span className="stat-value">{profile.following_count}</span>
                  <span className="stat-label">Takip</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">Katılım: {new Date(profile.created_at).toLocaleDateString('tr-TR')}</span>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>

      {!isPrivateProfile && (
        <div className="profile-content">
          <div className="profile-tabs">
            <button 
              className={`tab-btn ${activeTab === 'posts' ? 'active' : ''}`}
              onClick={() => setActiveTab('posts')}
            >
              Gönderiler
            </button>
            <button 
              className={`tab-btn ${activeTab === 'polls' ? 'active' : ''}`}
              onClick={() => setActiveTab('polls')}
            >
              Anketler
            </button>
          </div>

          <div className="tab-content">
            {activeTab === 'posts' ? (
              <PostList posts={posts} currentUsername={currentUser || undefined} onPostUpdate={handlePostUpdate} />
            ) : (
              <PollList polls={polls} onPollUpdate={handlePollUpdate} />
            )}
          </div>
        </div>
      )}
      
      {showAttributeModal && (
        <AttributeSelectionModal 
          onComplete={() => {
            setShowAttributeModal(false);
            fetchUserAttributes();
          }}
        />
      )}
    </div>
  );
};

export default Profile;