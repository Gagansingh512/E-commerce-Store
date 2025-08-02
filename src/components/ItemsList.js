import React, { useState, useEffect } from 'react';
import { itemsAPI, cartAPI } from '../services/api';
import { toast } from 'react-toastify';
import Cart from './Cart';
import OrderHistory from './OrderHistory';

const ItemsList = ({ user, onLogout }) => {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCart, setShowCart] = useState(false);
  const [showOrderHistory, setShowOrderHistory] = useState(false);

  useEffect(() => {
    fetchItems();
  }, []);

  const fetchItems = async () => {
    try {
      const response = await itemsAPI.getAll();
      setItems(response.data.items || []);
    } catch (error) {
      console.error('Error fetching items:', error);
      toast.error('Failed to load items');
    } finally {
      setLoading(false);
    }
  };

  const addToCart = async (itemId) => {
    try {
      await cartAPI.addItem({ item_id: itemId, quantity: 1 });
      toast.success('Item added to cart!');
    } catch (error) {
      console.error('Error adding to cart:', error);
      toast.error('Failed to add item to cart');
    }
  };

  const handleCheckout = async () => {
    try {
      // First get the cart to get cart ID
      const cartResponse = await cartAPI.getCart();
      const cartId = cartResponse.data.id;
      
      if (!cartId || !cartResponse.data.cart_items || cartResponse.data.cart_items.length === 0) {
        toast.warning('Your cart is empty!');
        return;
      }

      // Create order
      const response = await fetch('/orders', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify({ cart_id: cartId })
      });

      if (response.ok) {
        toast.success('Order successful!');
      } else {
        toast.error('Failed to create order');
      }
    } catch (error) {
      console.error('Error during checkout:', error);
      toast.error('Failed to create order');
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    onLogout();
  };

  if (loading) {
    return (
      <div className="container">
        <div className="header">
          <h1>Loading...</h1>
        </div>
      </div>
    );
  }

  return (
    <div className="container">
      <div className="header">
        <h1>Welcome, {user.username}!</h1>
      </div>

      <div className="top-buttons">
        <button className="btn btn-success" onClick={handleCheckout}>
          Checkout
        </button>
        <button className="btn btn-warning" onClick={() => setShowCart(true)}>
          Cart
        </button>
        <button className="btn btn-warning" onClick={() => setShowOrderHistory(true)}>
          Order History
        </button>
        <button className="btn" onClick={handleLogout}>
          Logout
        </button>
      </div>

      <div className="card">
        <h2>Available Items</h2>
        
        {items.length === 0 ? (
          <p>No items available</p>
        ) : (
          <div className="items-grid">
            {items.map((item) => (
              <div key={item.id} className="item-card">
                <h3>{item.name}</h3>
                <p>{item.description}</p>
                <p style={{ fontSize: '18px', fontWeight: 'bold', color: '#28a745' }}>
                  ${item.price}
                </p>
                <button 
                  className="btn btn-success"
                  onClick={() => addToCart(item.id)}
                >
                  Add to Cart
                </button>
              </div>
            ))}
          </div>
        )}
      </div>

      {showCart && (
        <Cart 
          onClose={() => setShowCart(false)} 
        />
      )}

      {showOrderHistory && (
        <OrderHistory 
          onClose={() => setShowOrderHistory(false)} 
        />
      )}
    </div>
  );
};

export default ItemsList;