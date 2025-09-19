import re
import time
import telebot, os
from telebot import types 
import subprocess
import requests
import psutil

version = "Xee Swapper"
global dir
dir = {}

# حفظ حالة الواجهة لكل chat مع ستاك للحالات السابقة
menu_state = {}  # chat_id -> { message_id, text, markup, as_caption, stack:[{...}, ...] }

class Initialization:
    def __init__(self) -> None:
        global dir 
        dir = {
            "bypass": {
                "Rs": "bypass/RsForBypass.txt",
                "bypass_session": "bypass/bypass_session.txt",
                "threads": "bypass/bypass_threads.txt",
                "switch": "bypass/Switch.txt",
            },
            "swapper": {
                "backup_session": "swapper/Backup_Session.txt",
                "main_session": "swapper/Main_Session.txt",
                "swapper_threads": "swapper/Swapper_threads.txt",
                "target_session": "swapper/Target_Session.txt",
                "backup_mode": "swapper/Backup_Mode.txt",
                "check_block": "swapper/Check_Block.txt",
            },
            "setting": {
                "proxy": "setting/proxy.txt",
                "webhook": "setting/webhook.txt",
                "bio": "setting/bio.txt",
                "sessions": "setting/sessions.txt",
                "auto_sessions": "setting/auto_sessions.txt",
                "swaps": "setting/swaps_tele_channel.txt",
                "Dis-Bypass Gif": "setting/Dis-Bypass Gif.txt",
                "Dis-Swap Gif": "setting/Dis-Swap Gif.txt",
            }
        }
        self.initialize_directories_and_files()

    def initialize_directories_and_files(self):
        for _, files in dir.items():
            try:
                first_file = next(iter(files.values()))
                os.makedirs(os.path.dirname(first_file), exist_ok=True)
            except StopIteration:
                continue
            self.create_files(files)

    def create_files(self, files):
        for key, file in files.items():
            if not os.path.exists(file): 
                with open(file, 'w') as f:
                    pass 

# تحميل id و token
id = open("files\\id.txt").read().strip()
token = open("files\\token.txt").read().strip()
bot = telebot.TeleBot(token)

settings= False
bypass = False
swapper = False
AccountInfo = []

class Runner:
    def __init__(self):
        self.tool_processes = {}
    def start_tool(self, bot, message, tool_name):
        tasks = os.popen("tasklist").read()
        if tool_name not in tasks:
            try:
                tool_process = subprocess.Popen([tool_name], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, shell=True)
                time.sleep(1)
                self.tool_processes[tool_name] = tool_process
                if not self.is_process_running(tool_process):
                    bot.send_message(message.chat.id, f"{tool_name} has stopped")
                    del self.tool_processes[tool_name]
            except Exception as e:
                bot.send_message(message.chat.id, f"Error starting {tool_name}: {e}")
        else:
            bot.send_message(message.chat.id, f"{tool_name} is already running")

    def is_process_running(self, process):
        return process.poll() is None
    def stop_or_terminate(self, bot, message, tool_name):
        k=None
        procname_without_extension = tool_name.replace('.exe', '')
        for process in psutil.process_iter():
            try:
                if process.name() == tool_name:
                    process.terminate()
                    k = True
                    if tool_name in self.tool_processes:
                        del self.tool_processes[tool_name]
                    bot.send_message(message.chat.id, f"{procname_without_extension} stopped")
                    break
            except Exception:
                continue
        if k==None:
            bot.send_message(message.chat.id, f"{procname_without_extension} not running")

def format_message():
    message = f"""
{version}
"""
    return message

def generate_inline_buttons(btn_names):
    markup = types.InlineKeyboardMarkup()
    for buttons in btn_names:
        if isinstance(buttons, list):
            row = []
            for b in buttons:
                if isinstance(b, (list, tuple)) and len(b) >= 2:
                    label = b[0]
                    data = b[1]
                else:
                    label = b
                    data = b
                row.append(types.InlineKeyboardButton(label, callback_data=str(data)))
            markup.row(*row)
        else:
            b = buttons
            if isinstance(b, (list, tuple)) and len(b) >= 2:
                label = b[0]
                data = b[1]
            else:
                label = b
                data = b
            markup.row(types.InlineKeyboardButton(label, callback_data=str(data)))
    return markup

def isMsg(message):
    return True

# ---- helpers for menu stack ----
def ensure_state(chat_id):
    if chat_id not in menu_state:
        menu_state[chat_id] = {"message_id": None, "text": None, "markup": None, "as_caption": False, "stack": []}

def set_menu_state(chat_id, message_id, text, markup, as_caption=False):
    ensure_state(chat_id)
    menu_state[chat_id]["message_id"] = message_id
    menu_state[chat_id]["text"] = text
    menu_state[chat_id]["markup"] = markup
    menu_state[chat_id]["as_caption"] = as_caption

def push_current_menu(chat_id):
    ensure_state(chat_id)
    cur = menu_state[chat_id]
    snapshot = {
        "message_id": cur.get("message_id"),
        "text": cur.get("text"),
        "markup": cur.get("markup"),
        "as_caption": cur.get("as_caption")
    }
    menu_state[chat_id]["stack"].append(snapshot)

def pop_and_restore_menu(chat_id):
    ensure_state(chat_id)
    stack = menu_state[chat_id]["stack"]
    if not stack:
        # nothing to restore -> restore to current submenu (do nothing) or main
        restore_main_menu(chat_id)
        return
    prev = stack.pop()
    # try editing the original message_id
    try:
        if prev.get("as_caption"):
            bot.edit_message_caption(chat_id=chat_id, message_id=prev["message_id"], caption=prev["text"], reply_markup=prev["markup"], parse_mode='Markdown')
        else:
            bot.edit_message_text(chat_id=chat_id, message_id=prev["message_id"], text=prev["text"], reply_markup=prev["markup"], parse_mode='Markdown')
        set_menu_state(chat_id, prev["message_id"], prev["text"], prev["markup"], prev.get("as_caption", False))
    except Exception:
        # fallback: send a new message with the previous menu
        try:
            sent = bot.send_message(chat_id, prev["text"] or format_message(), reply_markup=prev["markup"], parse_mode='Markdown')
            set_menu_state(chat_id, sent.message_id, prev["text"] or format_message(), prev["markup"], False)
        except Exception as e:
            print("pop_and_restore_menu fallback failed:", e)

def restore_main_menu(chat_id):
    btn_names = [["Swapper", "Bypass"], "Settings"]
    markup = generate_inline_buttons(btn_names)
    try:
        s = menu_state.get(chat_id)
        if s and s.get("message_id"):
            bot.edit_message_text(chat_id=chat_id, message_id=s["message_id"], text=format_message(), reply_markup=markup, parse_mode='Markdown')
            set_menu_state(chat_id, s["message_id"], format_message(), markup, False)
        else:
            sent = bot.send_message(chat_id, format_message(), reply_markup=markup, parse_mode='Markdown')
            set_menu_state(chat_id, sent.message_id, format_message(), markup, False)
    except Exception:
        try:
            sent = bot.send_message(chat_id, format_message(), reply_markup=markup, parse_mode='Markdown')
            set_menu_state(chat_id, sent.message_id, format_message(), markup, False)
        except Exception as e:
            print("restore_main_menu failed:", e)

# ---- UI update helper ----
def update_menu(message, text, markup=None, as_caption=False):
    chat_id = message.chat.id
    msg_id = message.message_id
    succeeded = False
    try:
        if as_caption:
            bot.edit_message_caption(chat_id=chat_id, message_id=msg_id, caption=text, reply_markup=markup, parse_mode='Markdown')
        else:
            bot.edit_message_text(chat_id=chat_id, message_id=msg_id, text=text, reply_markup=markup, parse_mode='Markdown')
        succeeded = True
        set_menu_state(chat_id, msg_id, text, markup, as_caption)
    except Exception:
        try:
            bot.edit_message_caption(chat_id=chat_id, message_id=msg_id, caption=text, reply_markup=markup, parse_mode='Markdown')
            succeeded = True
            set_menu_state(chat_id, msg_id, text, markup, True)
        except Exception:
            succeeded = False

    if not succeeded:
        try:
            sent = bot.send_message(chat_id, text, reply_markup=markup, parse_mode='Markdown')
            set_menu_state(chat_id, sent.message_id, text, markup, False)
        except Exception as e:
            print("update_menu fallback failed:", e)

def send_initial_start(message):
    x = format_message()
    btn_names = [["Swapper", "Bypass"], "Settings"]
    markup = generate_inline_buttons(btn_names)
    sent = bot.send_animation(message.chat.id,
                             "https://i.giphy.com/media/v1.Y2lkPTc5MGI3NjExZm80bnpnOGl5ejMxOXhoZ2dwZXV2MW01ZTdndDhoMTBtbWx3MnY5OSZlcD12MV9pbnRlcm5hbF9naWZfYnlfaWQmY3Q9Zw/vS9OEreb3nVNNjZw6s/giphy.gif",
                             caption=x, parse_mode='Markdown', reply_markup=markup)
    set_menu_state(message.chat.id, sent.message_id, x, markup, True)

def prompt_for_input(message, prompt_text, next_handler, *handler_args):
    chat_id = message.chat.id
    ensure_state(chat_id)
    # حفظ الحالة الحالية على الستاك قبل تغيير الرسالة
    push_current_menu(chat_id)
    # زر إلغاء
    cancel_markup = types.InlineKeyboardMarkup()
    cancel_markup.add(types.InlineKeyboardButton("Cancel", callback_data="CANCEL"))
    # حاول تعديل نفس الرسالة لعرض الطلب
    try:
        bot.edit_message_text(chat_id=chat_id, message_id=message.message_id, text=prompt_text, reply_markup=cancel_markup, parse_mode='Markdown')
    except Exception:
        try:
            bot.edit_message_caption(chat_id=chat_id, message_id=message.message_id, caption=prompt_text, reply_markup=cancel_markup, parse_mode='Markdown')
        except Exception:
            sent = bot.send_message(chat_id, prompt_text, reply_markup=cancel_markup, parse_mode='Markdown')
            # ضع id الرسالة الجديدة كمكان لانتظار الإدخال
            set_menu_state(chat_id, sent.message_id, prompt_text, cancel_markup, False)
    # رجاءً: تسجل الـ next step ليتم استلام رسالة المستخدم
    bot.register_next_step_handler(message, next_handler, *handler_args)

# ------------------ core handlers ------------------

def handle_command(message, text, from_callback=False):
    global settings,bypass,swapper
    try:
        if message.chat.id == int(id):
            if "/start" == text:
                if from_callback:
                    btn_names = [["Swapper", "Bypass"], "Settings"]
                    markup = generate_inline_buttons(btn_names)
                    update_menu(message, format_message(), markup=markup, as_caption=True)
                else:
                    send_initial_start(message)
            elif "Bypass" == text:
                bypass = True
                swapper = False
                settings = False
                btn_names = [["Run", "Close Tool"], ["Bypass Session"], ["R/s Released", "Auto Threads"], ["Switch Mode","Back"]]
                markup = generate_inline_buttons(btn_names)
                if from_callback:
                    update_menu(message, "Choice Button", markup=markup)
                else:
                    sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
                    set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)
            elif "Swapper" == text:
                swapper = True
                bypass = False
                settings = False
                btn_names = [["Run", "Close Tool"], ["Main Session", "Target Session"], ["Threads","Backup Mode"], ["Check Block","Back"]]
                markup = generate_inline_buttons(btn_names)
                if from_callback:
                    update_menu(message, "Choice Button", markup=markup)
                else:
                    sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
                    set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)
            elif "Settings" == text:
                settings = True
                bypass = False
                swapper = False
                btn_names = [["Proxy", "Webhook"], ["Bio","Auto Sessions"], ["SwapsChannel"], ["Bypass Gif ","Swapper Gif"], "Back"]
                markup = generate_inline_buttons(btn_names)
                if from_callback:
                    update_menu(message, "Choice Button", markup=markup)
                else:
                    sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
                    set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)
            else:
                if bypass:
                    bypass_handler(message, text)
                elif swapper:
                    swapper_handler(message, text)
                elif settings:
                    Settings_handler(message, text)
                else:
                    bot.reply_to(message, "Something went wrong... /start")
        else:
            bot.send_message(message.chat.id, "You are not allowed to use this bot..Contact @xeerider ..")
    except Exception as e:
        print(f"Error in handle_command: {e}")

@bot.message_handler(func=isMsg)
def start(message):
    text = message.text or ""
    handle_command(message, text)

@bot.callback_query_handler(func=lambda c: True)
def callback_query(call):
    try:
        data = call.data
        try:
            bot.answer_callback_query(call.id)
        except Exception:
            pass

        if data == "CANCEL":
            # إلغاء: استعادة آخر قائمة من الستاك
            pop_and_restore_menu(call.message.chat.id)
            return

        handle_command(call.message, data, from_callback=True)
    except Exception as e:
        print(f"Error in callback_query: {e}")

# ------------------ input-handlers that restore submenu ------------------

def handle_set_oneline_input(user_message, filename, key):
    chat_id = user_message.chat.id
    try:
        with open(filename,'w') as file:
            file.write(user_message.text if user_message.text else '')
        try:
            bot.send_message(id, f"*{key} Done.*", parse_mode='Markdown')
        except Exception:
            pass
    except Exception as e:
        try:
            bot.send_message(chat_id, "*Failed to write file*", parse_mode='Markdown')
        except Exception:
            pass
    # استعادة القائمة الفرعية التي كانت قبل الطلب
    pop_and_restore_menu(chat_id)

def handle_set_input_lines(user_message, filename, key):
    chat_id = user_message.chat.id
    try:
        with open(filename, 'w') as f:
            f.write('')
        content = ''
        if user_message.text:
            content = user_message.text
        elif user_message.document:
            content = document(user_message)
        lines = content.split('\n')
        with open(filename, 'a') as f:
            for line in lines:
                line = line.strip()
                if line:
                    f.write(line + '\n')
        try:
            bot.send_message(chat_id, f"{key} set.")
        except Exception:
            pass
    except Exception as e:
        try:
            bot.send_message(chat_id, "*Failed to set file*", parse_mode='Markdown')
        except Exception:
            pass
    pop_and_restore_menu(chat_id)

def handle_grabberforall(user_message, dir_path, what, isInfo = False, isDigit = False):
    chat_id = user_message.chat.id
    if isInfo:
        session = user_message.text
        info = grabber(session)
        if info != "":
            set_oneline_input_direct(info, dir_path, "@" + info.split("|")[4])
            pop_and_restore_menu(chat_id)
            return
        else:
            try:
                # عرض خطأ قصير ثم العودة للقائمة
                bot.send_message(chat_id, "*Invalid session*", parse_mode='Markdown')
            except Exception:
                pass
            pop_and_restore_menu(chat_id)
            return
    elif isDigit:
        if user_message.text and user_message.text.isdigit():
            set_oneline_input_direct(user_message.text, dir_path, what)
            pop_and_restore_menu(chat_id)
            return
        else:
            try:
                bot.send_message(chat_id, "*Invalid number*", parse_mode='Markdown')
            except Exception:
                pass
            pop_and_restore_menu(chat_id)
            return
    else:
        set_oneline_input_direct(user_message.text, dir_path, what)
        pop_and_restore_menu(chat_id)

def set_oneline_input_direct(value, filename = str, key = str):
    try:
        with open(filename,'w') as file:
            file.write(f"{value}")
        try:
            bot.send_message(id, f"*{key} Done.*", parse_mode='Markdown')
        except Exception:
            pass
    except Exception as e:
        print("Error writing file:", e)

# ------------------ existing logic ------------------

def grabber(session):
    global AccountInfo
    if check_session(session):
        x = get_fb_dtsg(session)
        AccountInfo.append(str(x))
        info_string = "|".join(str(i) for i in AccountInfo)
        return info_string
    else:
        return ""

def BackupMode(message):
    chat_id = message.chat.id
    text = message.text.lower()
    if "on" == text:
        set_oneline_input_direct("on", dir["swapper"]["backup_mode"], "Backup Mode")
        prompt_for_input(message, "*Backup Mode on.*\nSend Session", handle_grabberforall, dir["swapper"]["backup_session"], "Backup Sessions", True)
    elif "off" == text:
        set_oneline_input_direct("off", dir["swapper"]["backup_mode"], "Backup Mode")
        try:
            bot.send_message(chat_id, "*Backup Mode off.*", parse_mode='Markdown')
        except Exception:
            pass
        pop_and_restore_menu(chat_id)
    else:
        try:
            bot.send_message(chat_id, "*Invalid input*", parse_mode='Markdown')
        except Exception:
            pass
        pop_and_restore_menu(chat_id)

def set_input(message, filename, key):
    handle_set_input_lines(message, filename, key)

def document(message: types.Message) -> str:
    if message.document and message.document.mime_type == 'text/plain':
        File = requests.get('https://api.telegram.org/bot{0}/getFile?file_id={1}'.format(token, message.document.file_id)).json()['result']['file_path']
        inside_file = requests.get('https://api.telegram.org/file/bot{0}/{1}'.format(token, File))
        return inside_file.text
    return ''

def check_session(session : str):
    global AccountInfo
    url = "https://i.instagram.com/api/v1/accounts/current_user/?edit=true"
    headers = {
        "User-Agent": "Instagram 275.0.0.27.98 Android",
        "Cookie":"sessionid=" + session,
        "content-type": "application/x-www-form-urlencoded; charset=UTF-8"
    }
    try:
        response = requests.get(url,headers=headers)
    except Exception:
        return False
    if response.status_code == 200 and "fbid_v2" in response.text:
        user_data = response.json().get("user", {})
        username = user_data.get("username", "")
        trusted = user_data.get("trusted_username", "")
        fbid = str(user_data.get("fbid_v2", ""))
        email = user_data.get("email", "")
        phone = user_data.get("phone_number", "")
        AccountInfo = [session,fbid,email,phone,username,trusted]
        return True
    else:
        return False

def sessionextracter():
    tasks = os.popen("tasklist").read()
    if "sessionextracter.exe" not in tasks:
        subprocess.Popen(["sessionextracter.exe"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, shell=True)
        bot.send_message(id,"Starting sessionextracter process.")

def get_fb_dtsg(session):
    r2 = requests.Session()
    url = "https://accountscenter.instagram.com/?entry_point=app_settings"
    headers = {
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko)frel Safari/537.36",
        "Cookie": "sessionid=" + session,
    }
    try:
        r = r2.get(url, headers=headers)
    except Exception as e:
        try:
            bot.send_message(id, "[X] can't Get fb_dtsg value")
        except Exception:
            pass
        return
    if "DTSGInitData" in r.text:
        match = re.search(r'\["DTSGInitData",\[\],.*?"token":"([^"]+)"', r.text)
        if match:
            fb_dtsg = match.group(1)
            return fb_dtsg
    else:
        try:
            bot.send_message(id, "[X] can't Get fb_dtsg value")
        except Exception:
            pass
        return

def check_tools_status(message):
    excluded_files = [
        "setting/auto_sessions.txt", "setting/sessions.txt"
    ]
    settings_message = "\nSettings Files:\n"
    for file_name, file_path in dir["setting"].items():
        if file_path in excluded_files:
            continue
        if os.path.exists(file_path):
            try:
                with open(file_path, "r") as f:
                    settings_message += f"{file_name}: {f.read().strip()}\n"
            except Exception as e:
                settings_message += f"{file_name}: Error reading file: {e}\n"
        else:
            settings_message += f"{file_name}: File not found.\n"
    if settings_message:
        bot.send_message(message.chat.id, settings_message)

# ------------------ feature handlers (use prompt_for_input) ------------------

def bypass_handler(message, text):
    global bypass,swapper,settings
    if "Run" == text:
        threads_val = open(dir['bypass']['threads']).read().strip() if os.path.exists(dir['bypass']['threads']) else ""
        try:
            threads_int = int(threads_val) if threads_val else 0
        except ValueError:
            threads_int = 0
        if threads_int <= 1:
            runner.start_tool(bot, message, "by.exe")
        elif threads_int <= 3:
            runner.start_tool(bot, message, "by.exe")
        else:
            runner.start_tool(bot, message, "by.exe")
    elif "Close Tool" == text:
        threads_val = open(dir['bypass']['threads']).read().strip() if os.path.exists(dir['bypass']['threads']) else ""
        try:
            threads_int = int(threads_val) if threads_val else 0
        except ValueError:
            threads_int = 0
        if threads_int <= 1:
            runner.stop_or_terminate(bot, message, "by.exe")
        elif threads_int <= 3:
            runner.stop_or_terminate(bot, message, "by.exe")
        else:
            runner.stop_or_terminate(bot, message, "by.exe")
        if os.path.exists(dir['bypass']['switch']) and open(dir['bypass']['switch']).read().strip() == "on":
            swapper = True
            bypass = False
            settings = False
            btn_names = [["Run", "Close Tool"], ["Main Session", "Target Session"], ["Threads","Backup Mode"], ["Check Block","Back"]]
            markup = generate_inline_buttons(btn_names)
            time.sleep(0.5)
            try:
                bot.delete_message(chat_id=message.chat.id, message_id=message.message_id + 1)
            except Exception:
                pass
            bot.send_message(message.chat.id, "Bypass Closed Switch to Swapper..", reply_markup=markup)
    elif "Bypass Session" in text:
        prompt_for_input(message, "Set Bypass session.", handle_grabberforall, dir["bypass"]["bypass_session"], "Bypass Session", True)
    elif "Auto Threads" in text:
        prompt_for_input(message, "Set Bypass Threads ", handle_grabberforall, dir["bypass"]["threads"], "Threads", False, True)
    elif "R/s Released" in text:
        prompt_for_input(message, "Set R/s Released", handle_grabberforall, dir["bypass"]["Rs"], "Rs", False, True)
    elif "Switch Mode" in text:
        prompt_for_input(message, "Switch Mode on/off?", handle_grabberforall, dir["bypass"]["switch"], "Switch Mode")
    elif "Back" == text:
        bypass = False
        btn_names = [["Swapper", "Bypass"], "Settings"]
        markup = generate_inline_buttons(btn_names)
        try:
            update_menu(message, "Choice Button", markup=markup)
            set_menu_state(message.chat.id, message.message_id, "Choice Button", markup, False)
        except Exception:
            sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
            set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)

def swapper_handler(message, text):
    global swapper
    if "Run" == text:
        if os.path.exists(dir['swapper']['backup_mode']) and open(dir['swapper']['backup_mode']).read().strip() == "on":
            runner.start_tool(bot, message, "swapperwithbackup.exe")
        else:
            runner.start_tool(bot, message, "swapper.exe")
    elif "Close Tool" == text:
        if os.path.exists(dir['swapper']['backup_mode']) and open(dir['swapper']['backup_mode']).read().strip() == "on":
            runner.stop_or_terminate(bot, message, "swapperwithbackup.exe")
        else:
            runner.stop_or_terminate(bot, message, "swapper.exe")
    elif "Main Session" in text:
        prompt_for_input(message, "Set Main session.", handle_grabberforall, dir["swapper"]["main_session"], "Main Session", True)
    elif "Target Session" in text:
        prompt_for_input(message, "Set Target session.", handle_grabberforall, dir["swapper"]["target_session"], "Target Session", True)
    elif "Threads" in text:
        prompt_for_input(message, "Set Swapper Threads", handle_grabberforall, dir["swapper"]["swapper_threads"], "Threads", False, True)
    elif "Backup Mode" == text:
        prompt_for_input(message, "Backup Mode on/off?", BackupMode)
    elif "Check Block" == text:
        prompt_for_input(message, "Check Block on/off?", handle_grabberforall, dir["swapper"]["check_block"], "Check Block")
    elif "Back" == text:
        swapper = False
        btn_names = [["Swapper", "Bypass"], "Settings"]
        markup = generate_inline_buttons(btn_names)
        try:
            update_menu(message, "Choice Button", markup=markup)
            set_menu_state(message.chat.id, message.message_id, "Choice Button", markup, False)
        except Exception:
            sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
            set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)

def Settings_handler(message, text):
    global settings
    if "Proxy" in text:
        prompt_for_input(message, "Set Proxy .. ", handle_grabberforall, dir["setting"]["proxy"], "Proxy")
    elif "Webhook" in text:
        prompt_for_input(message, "Set Webhook", handle_grabberforall, dir["setting"]["webhook"], "Webhook")
    elif "Bio" in text: 
        prompt_for_input(message, "Set bio", handle_grabberforall, dir["setting"]["bio"], "Bio")
    elif "Auto Sessions" in text:
        prompt_for_input(message, "Send Sessions file.", handle_set_input_lines, dir["setting"]["sessions"], "Sessions")
        time.sleep(0.5)
        sessionextracter()
    elif "SwapsChannel" in text:
        prompt_for_input(message, "Make This Bot @Xeexswapperbot Admin and Send Your Channel ", handle_grabberforall, dir["setting"]["swaps"], "SwapsChannel")
    elif "Bypass Gif " in text:
        prompt_for_input(message, "Send Gif Link .. ", handle_grabberforall, dir["setting"]["Dis-Bypass Gif"], "Dis-Bypass Gif")
    elif "Swapper Gif" in text:
        prompt_for_input(message, "Send Gif Link .. ", handle_grabberforall, dir["setting"]["Dis-Swap Gif"], "Dis-Swap Gif")
    elif "Back" in text:
        settings = False
        btn_names = [["Swapper", "Bypass"], "Settings"]
        markup = generate_inline_buttons(btn_names)
        try:
            update_menu(message, "Choice Button", markup=markup)
            set_menu_state(message.chat.id, message.message_id, "Choice Button", markup, False)
        except Exception:
            sent = bot.send_message(message.chat.id, "Choice Button", reply_markup=markup)
            set_menu_state(message.chat.id, sent.message_id, "Choice Button", markup, False)

# ------------------ main ------------------

if __name__ == "__main__":
    Initialization()
    runner = Runner()
    while True:
        try:
            bot.polling(True)
        except Exception as e:
            print(f"Error in polling: {e}")
            time.sleep(3)
