"""COPX Engine - Core runtime for context evaluation and rule execution."""

import importlib.util
import logging
import signal
import sys
import time
from pathlib import Path
from typing import Any, Dict, List, Optional

from .context_manager import ContextManager

logger = logging.getLogger(__name__)

class Rule:
    """Represents a COPX rule with conditions and actions."""
    
    def __init__(self, name: str, priority: int, condition: str, action: str):
        self.name = name
        self.priority = priority
        self.condition = condition.strip()
        self.action = action.strip()
        self._action_module = None
        self._action_func = None

    def evaluate(self, ctx: Dict[str, Any]) -> bool:
        """Evaluate rule condition against current context."""
        try:
            # Split condition into parts
            parts = self.condition.split()
            if len(parts) < 3:
                return False

            # Get context value
            ctx_path = parts[0].split('.')
            value = ctx
            for part in ctx_path:
                if isinstance(value, dict) and part in value:
                    value = value[part]
                elif hasattr(value, part):
                    value = getattr(value, part)
                else:
                    return False
            
            # Get operator and threshold
            operator = parts[1]
            
            # Handle string comparison
            if operator == '!=':
                threshold = ' '.join(parts[2:])
                return str(value) != threshold
            
            # Handle numeric comparison
            try:
                value = float(value)
                threshold = float(parts[2])
            except (ValueError, TypeError):
                return False

            if operator == '>':
                return value > threshold
            elif operator == '<':
                return value < threshold
            elif operator == '>=':
                return value >= threshold
            elif operator == '<=':
                return value <= threshold
            elif operator == '==':
                return value == threshold
            
            return False

        except Exception as e:
            logger.error(f"Error evaluating rule {self.name}: {e}")
            return False

    def _load_action(self, action_path: str) -> None:
        """Load action module and function."""
        if self._action_module is not None:
            return
            
        try:
            # Parse action module and function
            module_name, func_name = action_path.split(".")
            
            # Load module from actions directory
            spec = importlib.util.spec_from_file_location(
                module_name,
                str(Path("actions") / f"{module_name}.py")
            )
            if spec is None or spec.loader is None:
                raise ImportError(f"Could not load action module: {module_name}")
            
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            
            # Get function
            self._action_module = module
            self._action_func = getattr(module, func_name)
            
        except Exception as e:
            logger.error(f"Error loading action {action_path}: {e}")
            raise

    def execute(self, ctx: Dict[str, Any]) -> None:
        """Execute rule action."""
        try:
            # Parse action call
            if "(" in self.action and ")" in self.action:
                action_path = self.action.split("(")[0]
                args_str = self.action.split("(")[1].split(")")[0]
                
                # Load action module and function
                self._load_action(action_path)
                
                # Parse arguments
                args = []
                if args_str:
                    # Replace context variables
                    message = args_str.strip('"').strip("'")
                    while "${" in message and "}" in message:
                        start = message.find("${")
                        end = message.find("}", start)
                        if start == -1 or end == -1:
                            break
                            
                        var_path = message[start+2:end].split(".")
                        var_value = ctx
                        for part in var_path:
                            var_value = var_value.get(part, {})
                        
                        message = message[:start] + str(var_value) + message[end+1:]
                    
                    args.append(message)
                
                # Execute action
                if self._action_func:
                    self._action_func(*args)
                    logger.debug(f"Rule {self.name} executed with args: {args}")
            
        except Exception as e:
            logger.error(f"Error executing rule {self.name}: {e}")

class Engine:
    """COPX runtime engine."""
    
    def __init__(self, config_path: str):
        self.context_manager = ContextManager(config_path)
        self.rules: List[Rule] = []

    def add_rule(self, rule: Rule) -> None:
        """Register a new rule."""
        self.rules.append(rule)
        # Sort rules by priority (highest first)
        self.rules.sort(key=lambda r: -r.priority)
        logger.info(f"Added rule: {rule.name} (priority: {rule.priority})")

    def evaluate_rules(self) -> None:
        """Evaluate all rules against current context."""
        # Get current context state
        ctx = self.context_manager.state
        
        # Log active rules
        active_rules = []
        for rule in self.rules:
            try:
                if rule.evaluate(ctx):
                    active_rules.append(rule.name)
                    rule.execute(ctx)
            except Exception as e:
                logger.error(f"Error evaluating rule {rule.name}: {e}")
        
        if active_rules:
            logger.info(f"Active rules: {', '.join(active_rules)}")
        else:
            logger.debug("No active rules")

    def run(self, runtime: Optional[int] = None) -> None:
        """Run the engine continuously or for specified time.
        
        Args:
            runtime: Optional number of seconds to run. If None, run indefinitely.
        """
        def handle_exit(signum, frame):
            logger.info("Shutting down COPX engine...")
            sys.exit(0)

        # Register signal handlers
        signal.signal(signal.SIGINT, handle_exit)
        signal.signal(signal.SIGTERM, handle_exit)

        logger.info("Starting COPX engine...")
        start_time = time.time()
        
        while True:
            try:
                # Check runtime limit
                if runtime is not None:
                    elapsed = time.time() - start_time
                    if elapsed >= runtime:
                        logger.info(f"Runtime limit ({runtime}s) reached, shutting down...")
                        break
                    
                # Update context
                updates = self.context_manager.update()
                if updates:
                    logger.info("Context updates:")
                    for source, data in updates.items():
                        logger.info(f"  {source}: {data}")
                
                # Evaluate rules
                self.evaluate_rules()
                
                # Simple fixed interval
                time.sleep(1)
                
            except KeyboardInterrupt:
                handle_exit(None, None)