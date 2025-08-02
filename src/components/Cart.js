import React, { useState, useEffect } from 'react';
import { cartAPI } from '../services/api';

const Cart = ({ onClose }) => {
  const [cart, setCart] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchCart();
  }, []);

  const fetchCart = async () => {
    try {
      const response = await cartAPI.getCart();
      setCart(response.data);
    } catch (error) {
      console.error('Error fetching cart:', error);
      // If cart doesn't exist, show empty cart
      setCart({ cart_items: [], total_amount: 0 });
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    onClose();
  };

  const cartContent = () => {
    if (loading) return 'Loading cart...';
    
    if (!cart || !cart.cart_items || cart.cart_items.length === 0) {
      return 'Your cart is empty';
    }

    return cart.cart_items.map((item) => (
      <div key={item.id} className="cart-item">
        <span>{item.item.name}</span>
        <span>Quantity: {item.quantity}</span>
        <span>Price: ${item.item.price * item.quantity}</span>
      </div>
    ));
  };

  return (
    <div className="modal">
      <div className="modal-content">
        <div className="modal-header">
          <h2>Shopping Cart</h2>
          <button className="close-btn" onClick={handleClose}>×</button>
        </div>
        <div className="modal-body">
          {cartContent()}
          {cart && cart.total_amount > 0 && (
            <div className="cart-total">
              <strong>Total: ${cart.total_amount}</strong>
            </div>
          )}
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={handleClose}>Close</button>
        </div>
      </div>
    </div>
  );
};

export default Cart;
