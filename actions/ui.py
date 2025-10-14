"""UI actions for COPX."""

import logging

logger = logging.getLogger(__name__)

def set_theme(theme: str):
    """Set the UI theme."""
    logger.info(f"[UI] Theme set to {theme}")

def show_alert(message: str):
    """Show an alert message."""
    logger.warning(f"[ALERT] {message}")

def log_info(message: str):
    """Log an informational message."""
    logger.info(f"[INFO] {message}")