// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Radio con bordes suavizados, bisel hundido y un punto de acento.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.RadioButton {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding,
                             implicitIndicatorHeight + topPadding + bottomPadding)
    padding: 6
    spacing: 10

    indicator: Rectangle {
        implicitWidth: 20
        implicitHeight: 20
        x: Math.round(control.text ? (control.mirrored ? control.width - width - control.rightPadding : control.leftPadding)
                                   : control.leftPadding + (control.availableWidth - width) / 2)
        y: Math.round(control.topPadding + (control.availableHeight - height) / 2)
        radius: width / 2
        antialiasing: true
        opacity: control.enabled ? 1 : 0.45

        gradient: Gradient {
            GradientStop {
                position: 0
                color: control.hovered || control.visualFocus ? control.palette.highlight : Qt.darker(control.palette.button, 1.25)
            }
            GradientStop {
                position: 1
                color: control.visualFocus ? control.palette.highlight : Qt.lighter(control.palette.button, 1.75)
            }
        }

        Rectangle {
            anchors.fill: parent
            anchors.margins: 2
            radius: width / 2
            antialiasing: true
            gradient: Gradient {
                GradientStop { position: 0; color: Qt.darker(control.palette.base, 1.35) }
                GradientStop { position: 1; color: Qt.lighter(control.palette.base, 1.3) }
            }
        }

        Rectangle {
            anchors.centerIn: parent
            width: 10
            height: 10
            radius: width / 2
            antialiasing: true
            visible: control.checked
            gradient: Gradient {
                GradientStop { position: 0; color: Qt.lighter(control.palette.highlight, 1.24) }
                GradientStop { position: 0.44; color: control.palette.highlight }
                GradientStop { position: 1; color: Qt.darker(control.palette.highlight, 1.32) }
            }
        }
    }

    contentItem: CheckLabel {
        leftPadding: control.indicator && !control.mirrored ? control.indicator.width + control.spacing : 0
        rightPadding: control.indicator && control.mirrored ? control.indicator.width + control.spacing : 0
        text: control.text
        font: control.font
        color: control.palette.windowText
        opacity: control.enabled ? 1 : 0.5
    }
}
