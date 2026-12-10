import 'package:flutter/material.dart';

void main() {
  runApp(const KalkulatorApp());
}

class KalkulatorApp extends StatelessWidget {
  const KalkulatorApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      debugShowCheckedModeBanner: false,
      title: 'Kalkulator',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.blue),
        useMaterial3: true,
      ),
      home: const KalkulatorPage(),
    );
  }
}

class KalkulatorPage extends StatefulWidget {
  const KalkulatorPage({super.key});

  @override
  State<KalkulatorPage> createState() => _KalkulatorPageState();
}

class _KalkulatorPageState extends State<KalkulatorPage> {
  String _output = '0';
  String _currentInput = '';
  double? _firstNum;
  String? _operator;
  bool _shouldResetInput = false;

  void _onButtonPressed(String value) {
    setState(() {
      if (value == 'C') {
        _output = '0';
        _currentInput = '';
        _firstNum = null;
        _operator = null;
        _shouldResetInput = false;
        return;
      }

      if (value == '⌫') {
        if (_currentInput.isNotEmpty && !_shouldResetInput) {
          _currentInput = _currentInput.substring(0, _currentInput.length - 1);
          _output = _currentInput.isEmpty ? '0' : _currentInput;
        }
        return;
      }

      if (['+', '-', '×', '÷'].contains(value)) {
        if (_currentInput.isNotEmpty) {
          _firstNum = double.tryParse(_currentInput);
          _operator = value;
          _shouldResetInput = true;
        } else if (_firstNum != null) {
          _operator = value;
          _shouldResetInput = true;
        }
        return;
      }

      if (value == '=') {
        if (_firstNum != null && _operator != null && _currentInput.isNotEmpty) {
          final secondNum = double.tryParse(_currentInput);
          if (secondNum != null) {
            double result = 0;
            switch (_operator) {
              case '+':
                result = _firstNum! + secondNum;
                break;
              case '-':
                result = _firstNum! - secondNum;
                break;
              case '×':
                result = _firstNum! * secondNum;
                break;
              case '÷':
                if (secondNum == 0) {
                  _output = 'Error';
                  _currentInput = '';
                  _firstNum = null;
                  _operator = null;
                  _shouldResetInput = true;
                  return;
                }
                result = _firstNum! / secondNum;
                break;
            }

            _output = _formatResult(result);
            _currentInput = _output;
            _firstNum = null;
            _operator = null;
            _shouldResetInput = true;
          }
        }
        return;
      }

      // Angka atau titik desimal
      if (_shouldResetInput) {
        _currentInput = value == '.' ? '0.' : value;
        _shouldResetInput = false;
      } else {
        if (value == '.' && _currentInput.contains('.')) {
          return;
        }
        if (_currentInput.isEmpty && value == '.') {
          _currentInput = '0.';
        } else {
          _currentInput += value;
        }
      }
      _output = _currentInput;
    });
  }

  String _formatResult(double val) {
    if (val % 1 == 0) {
      return val.toInt().toString();
    }
    return val.toStringAsFixed(6).replaceFirst(RegExp(r'\.?0+$'), '');
  }

  Widget _buildButton(String text, {Color? bgColor, Color? textColor}) {
    return Expanded(
      child: Padding(
        padding: const EdgeInsets.all(6),
        child: ElevatedButton(
          style: ElevatedButton.styleFrom(
            backgroundColor: bgColor ?? Colors.grey.shade200,
            foregroundColor: textColor ?? Colors.black87,
            padding: const EdgeInsets.symmetric(vertical: 20),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
            ),
          ),
          onPressed: () => _onButtonPressed(text),
          child: Text(
            text,
            style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Kalkulator Fathir(D0426010)'),
        centerTitle: true,
      ),
      body: Column(
        children: [
          Expanded(
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.all(24),
              alignment: Alignment.bottomRight,
              child: Text(
                _output,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(fontSize: 48, fontWeight: FontWeight.w500),
              ),
            ),
          ),
          const Divider(height: 1),
          Padding(
            padding: const EdgeInsets.all(8),
            child: Column(
              children: [
                Row(
                  children: [
                    _buildButton('C', bgColor: Colors.red.shade100, textColor: Colors.red.shade900),
                    _buildButton('⌫', bgColor: Colors.orange.shade100, textColor: Colors.orange.shade900),
                    _buildButton('÷', bgColor: Colors.blue.shade100, textColor: Colors.blue.shade900),
                    _buildButton('×', bgColor: Colors.blue.shade100, textColor: Colors.blue.shade900),
                  ],
                ),
                Row(
                  children: [
                    _buildButton('7'),
                    _buildButton('8'),
                    _buildButton('9'),
                    _buildButton('-', bgColor: Colors.blue.shade100, textColor: Colors.blue.shade900),
                  ],
                ),
                Row(
                  children: [
                    _buildButton('4'),
                    _buildButton('5'),
                    _buildButton('6'),
                    _buildButton('+', bgColor: Colors.blue.shade100, textColor: Colors.blue.shade900),
                  ],
                ),
                Row(
                  children: [
                    _buildButton('1'),
                    _buildButton('2'),
                    _buildButton('3'),
                    _buildButton('=', bgColor: Colors.blue, textColor: Colors.white),
                  ],
                ),
                Row(
                  children: [
                    _buildButton('0'),
                    _buildButton('.'),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}