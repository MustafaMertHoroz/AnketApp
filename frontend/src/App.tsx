import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import axios from 'axios';
import Sidebar from './components/common/Sidebar';
import Home from './pages/Home';
import Login from './pages/Login';
import Register from './pages/Register';
import Profile from './pages/Profile';
import Communities from './pages/Communities';
import CommunityDetail from './pages/CommunityDetail';
import SharedPoll from './pages/SharedPoll';
import Settings from './pages/Settings';
import SerialPollsPage from './pages/SerialPollsPage';
import AttributeSelectionModal from './components/attributes/AttributeSelectionModal';
import { API_BASE_URL } from './config/api';
import './App.css';

function App() {
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [username, setUsername] = useState<string>('');
  const [userAvatar, setUserAvatar] = useState<string>('');
  const [showAttributeModal, setShowAttributeModal] = useState(false);
  const [checkingAttributes, setCheckingAttributes] = useState(true);

  useEffect(() => {
    const savedUsername = localStorage.getItem('username');
    if (savedUsername) {
      setIsLoggedIn(true);
      setUsername(savedUsername);
      checkAttributeStatus(savedUsername);
      fetchUserProfile(savedUsername);
    } else {
      setCheckingAttributes(false);
    }
  }, []);

  const checkAttributeStatus = async (username: string) => {
    try {
      const response = await axios.get(`${API_BASE_URL}/attributes/check-status`, {
        headers: {
          'X-Username': username
        }
      });
      
      if (!response.data.has_set_attributes) {
        setShowAttributeModal(true);
      }
    } catch (error) {
      console.error('Error checking attribute status:', error);
    } finally {
      setCheckingAttributes(false);
    }
  };

  const fetchUserProfile = async (username: string) => {
    try {
      const response = await axios.get(`${API_BASE_URL}/users/${username}`);
      if (response.data.avatar_url) {
        setUserAvatar(response.data.avatar_url);
      }
    } catch (error) {
      console.error('Error fetching user profile:', error);
    }
  };

  const handleLogin = (username: string) => {
    setIsLoggedIn(true);
    setUsername(username);
    localStorage.setItem('username', username);
    checkAttributeStatus(username);
    fetchUserProfile(username);
  };

  const handleLogout = () => {
    setIsLoggedIn(false);
    setUsername('');
    setUserAvatar('');
    localStorage.removeItem('username');
  };

  return (
    <Router>
      <div className="App">
        <Sidebar isLoggedIn={isLoggedIn} username={username} userAvatar={userAvatar} onLogout={handleLogout} />
        <div className="main-content">
          <Routes>
            <Route path="/" element={<Home isLoggedIn={isLoggedIn} username={username} />} />
            <Route 
              path="/login" 
              element={
                isLoggedIn ? <Navigate to="/" /> : <Login onLogin={handleLogin} />
              } 
            />
            <Route 
              path="/register" 
              element={
                isLoggedIn ? <Navigate to="/" /> : <Register onLogin={handleLogin} />
              } 
            />
            <Route path="/profile/:username" element={<Profile />} />
            <Route path="/communities" element={<Communities currentUsername={username} />} />
            <Route path="/community/:id" element={<CommunityDetail />} />
            <Route path="/poll/share/:shareLink" element={<SharedPoll />} />
            <Route path="/serial-polls" element={<SerialPollsPage />} />
            <Route 
              path="/settings" 
              element={
                isLoggedIn ? <Settings /> : <Navigate to="/login" />
              } 
            />
          </Routes>
        </div>
      </div>
      {showAttributeModal && (
        <AttributeSelectionModal 
          onComplete={() => setShowAttributeModal(false)}
          isFirstLogin={true}
        />
      )}
    </Router>
  );
}

export default App;