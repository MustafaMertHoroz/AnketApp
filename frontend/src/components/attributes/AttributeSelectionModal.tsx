import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { API_BASE_URL } from '../../config/api';
import './AttributeSelectionModal.css';

interface Attribute {
  id: number;
  name: string;
  icon: string;
  color: string;
}

interface AttributeCategory {
  id: number;
  name: string;
  type: string;
  attributes: Attribute[];
}

interface AttributeSelectionModalProps {
  onComplete: () => void;
  isFirstLogin?: boolean;
}

const AttributeSelectionModal: React.FC<AttributeSelectionModalProps> = ({ onComplete, isFirstLogin = false }) => {
  const [categories, setCategories] = useState<AttributeCategory[]>([]);
  const [expandedCategories, setExpandedCategories] = useState<{ [key: number]: boolean }>({});
  const [selectedAttributes, setSelectedAttributes] = useState<{ [key: number]: number }>({});
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const currentUsername = localStorage.getItem('username');

  useEffect(() => {
    fetchCategories();
  }, []);

  useEffect(() => {
    if (categories.length > 0) {
      fetchUserAttributes();
    }
  }, [categories]);

  const fetchCategories = async () => {
    try {
      const response = await axios.get(`${API_BASE_URL}/attributes/categories`);
      setCategories(response.data);
      // İlk kategoriyi otomatik aç
      if (response.data.length > 0) {
        setExpandedCategories({ [response.data[0].id]: true });
      }
      setLoading(false);
    } catch (error) {
      console.error('Error fetching categories:', error);
      setError('Kategoriler yüklenemedi');
      setLoading(false);
    }
  };

  const fetchUserAttributes = async () => {
    if (!currentUsername || categories.length === 0) return;
    
    try {
      const response = await axios.get(`${API_BASE_URL}/attributes/user/${currentUsername}`);
      const userAttrs = response.data || [];
      
      // Kullanıcının mevcut sıfatlarını bul
      const existingAttrs: { [key: number]: number } = {};
      
      userAttrs.forEach((userAttr: any) => {
        // Her kategori için attribute'u bul
        categories.forEach(category => {
          const matchingAttr = category.attributes.find(
            attr => attr.name === userAttr.attribute && category.name === userAttr.category
          );
          if (matchingAttr) {
            existingAttrs[category.id] = matchingAttr.id;
          }
        });
      });
      
      setSelectedAttributes(existingAttrs);
    } catch (error) {
      console.error('Error fetching user attributes:', error);
    }
  };

  const handleAttributeSelect = (categoryId: number, attributeId: number) => {
    setSelectedAttributes({
      ...selectedAttributes,
      [categoryId]: attributeId
    });
  };

  const toggleCategory = (categoryId: number) => {
    setExpandedCategories({
      ...expandedCategories,
      [categoryId]: !expandedCategories[categoryId]
    });
  };

  const handleClose = () => {
    onComplete();
  };

  const handleSubmit = async () => {
    setSaving(true);
    setError('');

    try {
      const attributes = Object.entries(selectedAttributes).map(([categoryId, attributeId]) => ({
        category_id: parseInt(categoryId),
        attribute_id: attributeId
      }));

      console.log('Submitting attributes:', attributes);

      if (attributes.length > 0) {
        const response = await axios.post(`${API_BASE_URL}/attributes/set`, {
          attributes
        }, {
          headers: {
            'X-Username': currentUsername || ''
          }
        });
        console.log('Set attributes response:', response.data);
      }

      onComplete();
    } catch (error) {
      console.error('Error saving attributes:', error);
      setError('Sıfatlar kaydedilemedi');
      setSaving(false);
    }
  };

  if (loading) {
    return (
      <div className="attribute-modal-overlay">
        <div className="attribute-modal">
          <div className="loading">Yükleniyor...</div>
        </div>
      </div>
    );
  }

  if (categories.length === 0) {
    return null;
  }

  return (
    <div className="attribute-modal-overlay">
      <div className="attribute-modal expanded-view">
        <div className="modal-header">
          <h2>Sıfatlarınızı Seçin</h2>
          <button className="close-button" onClick={handleClose}>×</button>
        </div>

        <div className="categories-container">
          {categories.map((category) => (
            <div key={category.id} className="category-section">
              <button 
                className="category-header"
                onClick={() => toggleCategory(category.id)}
              >
                <span className="category-name">{category.name}</span>
                <span className="expand-icon">{expandedCategories[category.id] ? '▼' : '▶'}</span>
              </button>
              
              {expandedCategories[category.id] && (
                <div className="attributes-grid">
                  {category.attributes.map((attribute) => (
                    <button
                      key={attribute.id}
                      className={`attribute-item ${selectedAttributes[category.id] === attribute.id ? 'selected' : ''}`}
                      onClick={() => handleAttributeSelect(category.id, attribute.id)}
                      style={{
                        borderColor: selectedAttributes[category.id] === attribute.id ? attribute.color : 'transparent',
                        backgroundColor: selectedAttributes[category.id] === attribute.id ? `${attribute.color}15` : 'transparent'
                      }}
                    >
                      <span className="attribute-icon">{attribute.icon}</span>
                      <span className="attribute-name">{attribute.name}</span>
                    </button>
                  ))}
                </div>
              )}
            </div>
          ))}
        </div>

        {error && <div className="error-message">{error}</div>}

        <div className="modal-actions">
          <button
            className="submit-btn"
            onClick={handleSubmit}
            disabled={saving}
          >
            {saving ? 'Kaydediliyor...' : 'Kaydet'}
          </button>
        </div>
      </div>
    </div>
  );
};

export default AttributeSelectionModal;