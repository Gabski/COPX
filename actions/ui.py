def set_theme(theme: str):
    print(f"[UI] Theme set to {theme}")

def dim_display(level: float):
    print(f"[UI] Dimming display to {level*100:.0f}%")

def restore_display():
    print("[UI] Display restored")