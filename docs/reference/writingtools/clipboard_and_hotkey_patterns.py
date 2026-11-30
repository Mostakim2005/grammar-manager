# Extracted reference snippets from theJayTea/WritingTools (GPL-3.0)
# Source: Windows_and_Linux/WritingToolApp.py
# Purpose: Reference patterns for porting Windows hotkey debounce, clipboard
# capture/polling, and paste-with-restore logic into pure Go (internal/win32 & internal/pipeline).

# --- 1. Trigger Debounce / Spam Guard (lines 165-181) ---
    def check_trigger_spam(self):
        """
        Check if hotkey is being triggered too frequently (3+ times in 1.5 seconds).
        Returns True if spam is detected.
        """
        current_time = time.time()
        
        # Add current trigger
        self.recent_triggers.append(current_time)
        
        # Remove old triggers outside the window
        self.recent_triggers = [t for t in self.recent_triggers 
                            if current_time - t <= self.TRIGGER_WINDOW]
        
        # Check if we have too many triggers in the window
        return len(self.recent_triggers) >= self.MAX_TRIGGERS


# --- 2. Clipboard Backup, Ctrl+C Injection & Async Polling (lines 585-650) ---
    def _fire_ctrl_c_and_capture_async(self, holder):
        """
        Inject Ctrl+C now (must happen while focus is still on the user's
        source app, before the popup is shown), then poll the clipboard
        for the result in a background thread. Returns immediately so the
        popup can display with no perceptible delay.

        Slow systems' clipboard subsystems can take a while to populate
        after Ctrl+C â€” that's the whole reason this is async. The polling
        timeout is generous; an empty result after timeout means the user
        pressed the hotkey without actually selecting anything, which
        `process_option_thread` reports as a normal error.
        """
        try:
            clipboard_backup = pyperclip.paste()
        except Exception:
            clipboard_backup = ''

        self.clear_clipboard()

        kbrd = pykeyboard.Controller()
        try:
            kbrd.press(pykeyboard.Key.ctrl.value)
            kbrd.press('c')
            kbrd.release('c')
            kbrd.release(pykeyboard.Key.ctrl.value)
        except Exception as e:
            logging.error(f'Error simulating Ctrl+C: {e}')

        def _poll_clipboard():
            # Lock so concurrent hotkey presses don't trample each other's
            # in-flight captures.
            with self._capture_lock:
                text = ''
                try:
                    deadline = time.time() + 2.0
                    while time.time() < deadline:
                        try:
                            text = pyperclip.paste() or ''
                        except Exception as e:
                            logging.error(f'Error reading clipboard during poll: {e}')
                            text = ''
                        if text:
                            break
                        time.sleep(0.05)
                    holder.text = text
                    logging.debug(f'Captured selected text (len={len(text)})')
                finally:
                    try:
                        pyperclip.copy(clipboard_backup)
                    except Exception as e:
                        logging.error(f'Error restoring clipboard: {e}')
                    holder.ready.set()

        threading.Thread(target=_poll_clipboard, daemon=True).start()

    @staticmethod
    def clear_clipboard():
        """
        Clear the system clipboard.
        """
        try:
            pyperclip.copy('')
        except Exception as e:
            logging.error(f'Error clearing clipboard: {e}')


# --- 3. Text Replacement via Ctrl+V & Clipboard Restore (lines 778-837) ---
    def replace_text(self, new_text):
        """
        Replaces the text by pasting in the LLM generated text. With "Key Points" and "Summary", invokes a window with the output instead.
        """
        error_message = 'ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST'

        # Confirm new_text exists and is a string
        if new_text and isinstance(new_text, str):
            self.output_queue += new_text
            current_output = self.output_queue.strip()  # Strip whitespace for comparison

            # If the new text is the error message, show a message box
            if current_output == error_message:
                self.show_message_signal.emit('Error', 'The text is incompatible with the requested change.')
                return

            # Check if we're building up to the error message (to prevent partial pasting)
            if len(current_output) <= len(error_message):
                clean_current = ''.join(current_output.split())
                clean_error = ''.join(error_message.split())
                if clean_current == clean_error[:len(clean_current)]:
                    return

            logging.debug('Processing output text')
            try:
                # For Summary and Key Points, show in response window
                if hasattr(self, 'current_response_window'):
                    self.current_response_window.append_text(new_text)
                    
                    # If this is the initial response, add it to chat history
                    if len(self.current_response_window.chat_history) == 1:  # Only original text exists
                        self.current_response_window.chat_history.append({
                            "role": "assistant",
                            "content": self.output_queue.rstrip('\n')
                        })
                else:
                    # For other options, use the original clipboard-based replacement
                    clipboard_backup = pyperclip.paste()
                    cleaned_text = self.output_queue.rstrip('\n')
                    pyperclip.copy(cleaned_text)
                    
                    kbrd = pykeyboard.Controller()
                    def press_ctrl_v():
                        kbrd.press(pykeyboard.Key.ctrl.value)
                        kbrd.press('v')
                        kbrd.release('v')
                        kbrd.release(pykeyboard.Key.ctrl.value)

                    press_ctrl_v()
                    time.sleep(0.2)
                    pyperclip.copy(clipboard_backup)

                if not hasattr(self, 'current_response_window'):
                    self.output_queue = ""

            except Exception as e:
                logging.error(f'Error processing output: {e}')
        else:
            logging.debug('No new text to process')
